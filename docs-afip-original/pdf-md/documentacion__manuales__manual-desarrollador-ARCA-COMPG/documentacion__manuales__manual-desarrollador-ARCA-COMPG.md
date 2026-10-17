---
source_pdf: documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf
pages: 203
---

> **Fuente original:** [documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf](../../assets/pdf/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0001-00.png)


Manuales para el desarrollador 

# **Facturación** 

**RG 4291 – Proyecto FE v4.7** 

**Agencia de Recaudación y Control Aduanero Subdirección General de Sistemas y Telecomunicaciones** 

ARCA-SDG SIT 

Revisión correspondiente al 1 de Septiembre de 2026 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0002-00.png)


### **Historial de modificaciones** 

|**Ver**|**Fecha**|**Edición**|**Descripción**|
|---|---|---|---|
|0.1|08-09-2010|SDG SIT/DIF|Versión inicial del documento|
|1.1|18-03-2011|SDG SIT/DIF|Se agrega ítem 1.5 con Dirección URL de Homologa-<br>ción y Producción del ws.<br>Se agrega el punto “Operaciones a realizar según la<br>RG de aplicación.” En este se indica que métodos se<br>utilizan para CAE y cuales para CAEA<br>Mejora en el detalle de los objetos necesarios envia-<br>dos en un request.<br>Mejora en la descripción de las validaciones de nego-<br>cio y exposición de los campos.<br>Se permite como receptor del comprobante a sujetos<br>identificados como no categorizados.<br>En método FECAESolicitar y FECAEARegInformativo:<br>se corrigen leyendas sobre códigos de error, se agre-<br>gan nuevas validaciones.<br>Se agrega lógica a los datos informados sobre el ele-<br>mento “Opcionales” de los métodos FECAESolicitar y<br>FECAEARegInformativo.<br>Se corrige precisión en las definiciones de los atributos<br>enviados en los request y response.<br>Se mejora la descripción de la operatoria ante errores<br>y se agregan ejemplos para FECAEARegInformativo.<br>Con el fin de guiar al desarrollador sobre los cambios<br>impactados en el presente release se adjuntaANEXO<br>1<br> a modo descriptivo sobre los códigos de errores que<br>el nuevo relese soporta.|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0003-00.png)


|2.0|15-04-2011|SDG SIT/DIF|Se agrega funcionalidad y se adaptan los métodos pú-<br>blicos con el fin de soportar comprobantes tipo “C” se-<br>gún Resolución General AFIP Nº 3067/2011.<br>A quienes tengan que desarrollar el cliente consumidor<br>del servicio para informar comprobantes tipo “C” con-<br>sultarANEXO 2<br>.<br>Error en la documentación del Relese 1.1. Se mueve el<br>código 1413 de la grilla de excluyentes a no excluyen-<br>tes.|
|---|---|---|---|
|2.1|22-07-2013|SDG SIT/DIF|Comprobante Bienes Usados<br>Se agrega validación sobre el código 10000, empadro-<br>namiento en bienes usados.<br>Se agregan los código 10075, 10076, 10077, 10078,<br>10079, 10080, 10081, 10082, 10083, 10084, 10085.<br>Se modifican los código 10007, 10012, 10015, 10043,<br>10044,10045,10047,10048,10068|
|2.2|03-10-2014|SDG SIT/DIF|Comprobante Bienes Usados<br>Se reemplazan los códigos Opcionales 51, 52 y 53 por<br>91, 92 y 93 respectivamente.<br>Por el cambio de códigos Opcionales se modifican las<br>descripciones de las validaciones de los códigos<br>10077, 10078 ,10079 ,10080 ,10081 ,10082 ,10083<br>,10084,10085|
|2.3|09-10-2014|SDG SIT/DIF|Se adaptan los métodos públicos con el fin de incorpo-<br>rar las alícuotas identificadas en la Ley 26982.|
|2.4|22-10-2014|SDG SIT/DIF|Se adaptan los métodos públicos con el fin de incorpo-<br>rar mediante códigos Opcionales lo expuesto en la Re-<br>solución General 3668<br>Se agregan los códigos: 10086, 10087, 10088, 10089,<br>10090,10091,10092,10093,10094,10095|
|2.5|01-04-2014|SDG SIT/DIF|Se adaptan los métodos públicos con el fin de incorpo-<br>rar la autorización de comprobantes C a los contribu-<br>yentes exentos en el impuesto.|
||||Se agregan los códigos 10096|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0004-00.png)


|2.6|01-07-2015|SDG SIT/DIF|Se adaptan los métodos públicos con el fin de incorpo-<br>rar los comprobantes tipo M y los códigos de opciona-<br>les según  la Resolución General 3749.<br>Se modifican los códigos 10066 y 1100.<br>Para comprobantes M se modificaron los sig. códigos:<br>10000, 10007, 10012, 10013, 10017, 10019, 10020,<br>10021, 10040, 10051, 10061, 10063, 10068<br>Para dar soporte a RG3749 se dan de alta los sig. có-<br>digos:<br>10097, 10098, 10099, 10110, 10111, 10112, 10113, 10114,<br>10115<br>Se agrega la descripción de la validación 1427.<br>Se agrega la validación 1428.<br>Se agrega información sobre canales de atención y sitios de<br>consultas|
|---|---|---|---|
|2.7|01-01-2016|SDG SIT/DIF|Código 10017. Por error de documentación se en-<br>contraba dentro del grupo de las validaciones exclu-<br>yentes.<br>Para dar soporte a RG3779 se dan de alta los sig. có-<br>digos:|
||||10116,10117,10118|
|2.8|01-09-2016|SDG SIT/DIF|Se agrega estructura <Observaciones> dentro de <FE-<br>CAEASolicitarResult><ResultGet> para soportar códi-<br>gos de observación al momento de solicitar un CAEA.<br>Alta del código 15100 como validación no excluyente<br>al momento de solicitar un CAEA.<br>Alta de los códigos 1429, 1430, 1431 como validacio-<br>nes no excluyentes al momento de informar un com-<br>probante.|
||||Baja del código 1428,15013|
|2.9|13-03-2017|SDG SIT/DIF|Se modifican los códigos 10040, 806, 807<br>Se dan de alta los códigos 10119, 10120, 10121,<br>10122, 808, 809, 810 y 811 comprobantes asociados<br>88, 991.<br>Para dar soporte a la RG 4004-E se dan de alta los<br>sig. códigos: 10123, 10124, 10125, 10126, 10127,<br>10128, 10129, 10130, 10131, 10132 y se modifican los<br>sig. 10040,10054,10112|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0005-00.png)


|2.10|09/08/2017|SDG SIT/DIF|Se agrega estructura de Compradores para dar sopor-<br>te a receptores múltiples. Los códigos para dar soporte<br>a esta nueva estructura van de 10133 al 10150<br>Se agrega en el manual la validación correspondiente<br>al código 10119 y 10070.<br>Se da de alta el código 11002.<br>Se agrega la validación 10151 para cuando envía cuit<br>en comprobantes asociados.<br>Se agrega la validación 1432 con el fin de limitar el in-<br>greso de compradores múltiples por régimen informati-<br>vo de CAEA.|
|---|---|---|---|
|2.11|01/08/2018|SDG SIT/DIF|Se habilita autorización de comprobantes C mediante<br>la modalidad CAEA según RG 4291.<br>Se modifica el período de solicitud del CAEA.  Se agre-<br>ga opción para solicitarlo dentro de cada quincena.<br>Se modifican las validaciones de los códigos 1417,<br>1418, 1419, 1422, 10014, 10015 con el fin de dar so-<br>porte a todos los comprobantes B > a $10000 según<br>RG 4291. La validación de $10000, será la resultante<br>de importe total * cotización. En caso de mon_id = PES<br>la cotización siempre es =1.<br>Se modifica el código 700, se agregan recibos tipo A,<br>B, C y M<br>Se modifica el código 1404 se agregan comprobantes<br>tipos B y C<br>Se modifica el código 1405, se agregan comprobantes<br>tipo C<br>Baja de los códigos 1430, 15100<br>Se modifican las validaciones 15006, 15010<br>Se agregan validaciones desde el código 1433 al<br>1445.<br>Se agregan las sig. validaciones<br>10152,10071,15015,15014.<br>Se da de baja la validación 15007|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0006-00.png)


|2.12|01/10/2018|SDG SIT/DIF|Se amplía el campo punto de venta de numérico de 4<br>a numérico de 5 a partir del dia 01/10/2018.<br>Se modifica estructura del mensaje de respuesta del méto-<br>do público`FEParamGetPtosVenta, atributo PtoVen-`<br>`ta.`<soap:Body><FEParamGetPtosVentaResponse><FEPara-<br>mGetPtosVentaResult><ResultGet><PtoVenta><Nro> de<br>short a int.<br>Se modifica la estructura general de los mensajes de<br>respuesta incluyendo información adicional al header<br>del response (ver punto 1.4).<br>Se modifican las validaciones de los sig. Códigos 1206, 1300,<br>10004, 10101, 11000.<br>Se modifica la validación 10119, pasa de 50% a un<br>20%.|
|---|---|---|---|
|2.13 –<br>Beta 1|01/11/2018|SDG SIT/DIF|Se agregan comprobantes “Factura de Crédito”<br>Se modifican los sig. códigos para modalidad de auto-<br>rización CAE:<br>10000, 10003, 10007, 10015, 10016, 10040, 10042,<br>10068, , 10151, 10152<br>Se dan de alta los sig. códigos para modalidad de au-<br>torización CAE:<br>10153, 10154, 10155, 10156, 10157, 10158, 10159,<br>10160, 10161, 10162, 10163, 10164, 10165, 10166,<br>10167, 10168, 10169, 10170, 10171, 10172, 10173,<br>10174, 10175, 10176, 10177, 10178, 10179, 10180,<br>10181, 10182, 10183, 10184, 10185<br>Se modifican los sig. códigos para modalidad de auto-<br>rización CAEA:<br>Se dan de alta los sig. códigos para modalidad de au-<br>torización CAEA:|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0007-00.png)


|2.13 –<br>Beta 2|16/01/2019|SDG SIT/DIF|Se agregan declaraciones sobre el campo CbteFch,<br>FchVtoPago<br>Se agregan observaciones sobre el campo CbtesAso-<br>c.CbteFch<br>Se da baja la validación 10000 orden 12, 10179, 10182<br>Se modifica validación 10000 orden 4<br>Se modifica la validación  10016, 10040, 10184, 10185<br>Se dan de alta los códigos 10186,10187,10188|
|---|---|---|---|
|2.13|11/03/2019|SDG SIT/DIF|Se agrega referencia comercial para dar soporte a fac-<br>turas de crédito mediante campo en estructura <Opcio-<br>nales><br>Se dan de alta los códigos 10189, 10190, 10191,<br>10192<br>Se modifican las validaciones 10154,10169,10170|
|2.14|01/05/2019|SDG SIT/DIF|Se da de alta la validación 10193<br>Se da de baja la validación 10185<br>Se modifican las validaciones de los códigos 1415,<br>1417, 1418, 1419, 1422, 10014, 10015 con el fin de<br>dar soporte a todos los comprobantes B > a $10000<br>según Resolución General 4444/2019. La validación<br>de $10000, será la resultante de importe total * cotiza-<br>ción. En caso de mon_id = PES la cotización siempre<br>es =1.|
|2.15|01/07/2019|SDG SIT/DIF|Se da de alta el código 10194 para modalidad de auto-<br>rización CAE.<br>Se modifican los sig. códigos para modalidad de auto-<br>rización CAEA: 10003, 700, 711, 807, 808<br>Se dan de alta los sig. códigos para modalidad de au-<br>torización CAEA:  812, 813, 1446, 1450, 1451, 1452,<br>1453, 1454, 1455, 1456, 1457, 1458, 1459, 1460,<br>1461, 1462, 1463, 1464, 1465, 1466, 1467, 1468,<br>1469, 1470, 1471, 1472, 1474, 1475, 1476, 1477,<br>1478,1479,1480,1481,1482,1483,1486,1487,1488|
|2.16|01/11/2019|SDG SIT/DIF|Se da de alta el código 10195 para modalidad de auto-<br>rización CAE.<br>Se da de alta el código 1489 para modalidad de autori-<br>zación CAEA.|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0008-00.png)


|2.17|26/02/2020|SDG SIT/DIF|Se modifica validación sobre los topes de facturación<br>con el fin de aplicar las adecuaciones indicadas en la<br>Resolución General AFIP N° 4444/2019.<br>Los códigos que se modifican son: 1415, 1417, 1418,<br>1419,1422,10014,10015.|
|---|---|---|---|
|2.18 –<br>Beta 1|01/05/2020|SDG SIT/DIF|ADECUACIONES  RESOLUCIÓN GENERAL N°<br>4.540/2019<br>Se agrega estructura PeriodoAsoc para los métodos<br>FECAEARegInformativo, FECAESolicitar, FEComp-<br>Consultar.<br>Para modalidad de autorización con CAE, se dan de<br>alta los códigos del 10196 al 10199 y del 10203 al<br>10213<br>Para la modalidad de autorización con CAEA, se dan<br>de alta los códigos del 1490 al 1504<br>|
|2.18|18/06/2020|SDG SIT/DIF|ADECUACIONES  RESOLUCIÓN GENERAL N°<br>4.540/2019<br>Para CAE, código 10209 pasa de rechazar a observar.<br>Para CAEA,código 1500pasa de rechazar a observar.|
|2.19|19/10/2020|SDG SIT/DIF|Adecuación para que el campo opcional 23 – Referen-<br>cia Comercial deje de ser exclusivo para Facturas de<br>Crédito, ahora se puede usar para el resto de los com-<br>probantes habilitados. Para CAE se modifica valida-<br>ción del código 10169, 10189. Para CAEA se modifica<br>validación del código 1466, 1482<br>Para la modalidad de autorización CAEA, se adaptan<br>los métodos públicos con el fin de incorporar mediante<br>códigos Opcionales lo expuesto en la Resolución Ge-<br>neral 3668. Se agregan los códigos: 1505, 1506, 1507,<br>1508, 1509, 1510, 1511, 1512<br>Se dan de baja los códigos 10087, 10093<br>Para la modalidad CAE el código 10195 pasa de ob-<br>servar a rechazar cuando el receptor del comprobante<br>se encuentra en condición de apócrifo a la fecha de<br>autorización del comprobante.|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0009-00.png)


|2.20|29/01/2021|SDG SIT/DIF|Para la modalidad de autorización CAE y CAEA, se adaptan<br>los métodos públicos con el fin de incorporar mediante<br>códigos Opcionales y solo para las facturas de crédito el<br>identificar que representa si se transfiere al sistema de<br>circulación abierta o al agente de depósito colectivo.<br>Para CAE<br>Se modifican los códigos 10169, 10170 y 10172<br>Se dan de alta los códigos 10214, 10215 y 10216<br>Para CAEA<br>Se modifican los códigos 1466, 1467, 1469<br>Se dan de alta los códigos 1513, 1514, 1515|
|---|---|---|---|
|2.21|01/06/2021|SDG SIT/DIF|ADECUACIONES LEY 27.618 “REGIMEN DE SOSTENIMIENTO<br>E INCLUSIÓN FISCAL PARA PEQUEÑOS COTRIBUYENTES”<br>Para CAE, se modifica el código 10063, 10149, 10177<br>Se da de alta el código 10217.<br>Para CAEA, se modifica el código 1402, 1474<br>Se da de alta el código 1516.|
|2.22|07/09/2021|SDG SIT/DIF|Para CAE 10177<br>Para CAEA 1474|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0010-00.png)


|3.0 –<br>Beta 1|15/10/2022|SDG SIT/DIF|Según la RG 5259/2022 de remitos Cárnicos y la RG<br>5264/2022 de remitos Harinero, procedemos a hacer<br>las adecuaciones del servicio mediante las sig. actuali-<br>zaciones:<br>Se agrega un método público “FEParamGetActivida-<br>des“, que permite determinar todas las actividades vi-<br>gentes del emisor del comprobante.<br>Se agrega para CAE y para CAEA una estructura de<br>actividades vinculadas al comprobante tanto en la emi-<br>sión de CAE, en el régimen de información de CAEA y<br>en las consultas de los comprobantes ya autorizados.<br>Se agregan una lista de códigos con validaciones con<br>el objetivo de controlar las actividades y los remitos<br>asociados según corresponda. Ver Anexo<br>Para CAE, se dan de alta los sig. códigos<br>10218, 10219, 10220, 10221, 10222, 10223, 10224,<br>10225, 10226, 10227, 10228, 10229, 10230, 10231,<br>10232<br>De obtenerse los sig. códigos de validación:<br>10225,10226,10227,10228,10229,10230,10231<br>Si la actividad es Cárnica y la fecha de emisión se en-<br>cuentra comprendida entre el 15/11/2022 y el<br>14/12/2022 los códigos SOLO observan el comproban-<br>te. Con fecha igual o posterior al 15/12/2022 los com-<br>probantes pasan a quedar rechazados.<br>Si la actividad es Harina y la fecha de emisión se en-<br>cuentra comprendida entre el 01/02/2023 y el<br>28/02/2023 los códigos SOLO observan el comproban-<br>te. Con fecha igual o posterior al 01/03/2023 los com-<br>probantes pasan a quedar rechazados.<br>Para CAEA, se dan de alta los sig. códigos<br>16000, 16001, 16002, 16003, 16004, 16005, 16006,<br>16007, 16008, 16009, 16010, 16011, 16012, 16013,<br>16014<br>Se modifican los siguientes códigos: Para CAE: 10120,<br>10121,10122. Para CAEA: 806,809,810,811|
|---|---|---|---|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0011-00.png)


|3.0|01/12/2022|SDG SIT/DIF|Según la RG 5259/2022 de remitos Cárnicos y la RG<br>5264/2022 de remitos Harinero, procedemos a hacer<br>las adecuaciones del servicio mediante las sig. actuali-<br>zaciones:<br>Se agrega un método público “FEParamGetActivida-<br>des“, que permite determinar todas las actividades vi-<br>gentes del emisor del comprobante.<br>Se agrega para CAE y para CAEA una estructura de<br>actividades vinculadas al comprobante tanto en la emi-<br>sión de CAE, en el régimen de información de CAEA y<br>en las consultas de los comprobantes ya autorizados.<br>Se agregan una lista de códigos con validaciones con<br>el objetivo de controlar las actividades y los remitos<br>asociados según corresponda. Ver Anexo<br>Para CAE, se dan de alta los sig. códigos<br>10218, 10219, 10220, 10221, 10222, 10223, 10224,<br>10225, 10226, 10227, 10228, 10229, 10230, 10231,<br>10232<br>De obtenerse los sig. códigos de validación:<br>10225,10226,10227,10228,10229,10230,10231<br>Si la actividad es Cárnica y la fecha de emisión se en-<br>cuentra comprendida entre el 15/11/2022 y el<br>14/12/2022 los códigos SOLO observan el comproban-<br>te. Con fecha igual o posterior al 15/12/2022 los com-<br>probantes pasan a quedar rechazados.<br>Si la actividad es Harina y la fecha de emisión se en-<br>cuentra comprendida entre el 01/02/2023 y el<br>28/02/2023 los códigos SOLO observan el comproban-<br>te. Con fecha igual o posterior al 01/03/2023 los com-<br>probantes pasan a quedar rechazados.<br>Para CAEA, se dan de alta los sig. códigos<br>16000, 16001, 16002, 16003, 16004, 16005, 16006,<br>16007, 16008, 16009, 16010, 16011, 16012, 16013,<br>16014<br>Se modifican los siguientes códigos: Para CAE: 10120,<br>10121,10122. Para CAEA: 806,809,810,811|
|---|---|---|---|
|3.1|01/01/2023|SDG SIT/DIF|Se modifica validación 10119. El tipo de cambio no po-<br>drá ser inferior al 20% ni superior en un 200% del que<br>suministra ARCA como orientativo de acuerdo a la co-<br>tización oficial.|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0012-00.png)


|3.2|12/12/2023|SDG SIT/DIF|Se modifica validación 10119. El tipo de cambio no po-<br>drá superior en un 400% del que suministra ARCA<br>como orientativo de acuerdo a la cotización oficial.|
|---|---|---|---|
|3.3|04/01/2024|SDG SIT/DIF|Se modifica validación 10119. El tipo de cambio no po-<br>drá ser inferior al 2% ni superior en un 400% del que<br>suministra ARCA como orientativo de acuerdo a la co-<br>tización oficial.<br>Adecuaciones en el sistema de alertas y monitoreo en<br>la emisión de comprobantes.<br>Para CAE, se dan de alta los siguientes códigos:<br>10234, 10235, 10236<br>Para CAEA, se dan de alta los siguientes códigos: 814,<br>815,816,817|
|3.4|17/05/2024|SDG SIT/DIF|Adecuaciones en el sistema de alertas y monitoreo en<br>la emisión de comprobantes.<br>Para CAE, se dan de alta los siguientes códigos:<br>10237, 10238<br>Para CAEA, se dan de alta los siguientes códigos: 818,<br>819|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0013-00.png)


|4.0<br>17/03/2025|SDG SIT/DIF|Se agregan los siguientes campos nuevos:<br><CanMisMonExt><br><CondicionIVAReceptorId><br>Asimismo se agregan los siguientes códigos de erro-<br>res/observaciones:<br>Para CAE, se dan de alta los siguientes códigos:<br>10239, 10240, 10241,10242, 10243, 10245, 10246<br>Para CAEA, se dan de alta los siguientes códigos: 820,<br>821, 822, 823, 824, 825, 826<br>Se modifica el código de error: para CAE 10038 y para<br>CAEA 726 correspondiente al campo MonCotiz. Si se<br>indica que el pago del comprobante se realiza en la<br>misma moneda extranjera que la factura, la cotización<br>de la moneda provista debe coincidir exactamente con<br>la registrada en las bases de ARCA para el día hábil<br>anterior a la fecha de emisión del comprobante, si esta<br>es anterior a la fecha actual, o bien con la registrada<br>para el día hábil anterior a la fecha actual, si la fecha<br>de emisión es posterior a esta. En caso contrario, se<br>puede omitir el campo de Cotización de Moneda.<br>Se modifica el método “FEParamGetCotizacion”, agre-<br>gando de forma opcional la fecha de la cotización a<br>querer consultar. Se agrega el código de error 12002<br>para validar el nuevo campo.<br>También se agrega nuevo método "FEParamGetCon-<br>dicionIvaReceptor" para recuperar los valores de refe-<br>rencia de los códigos correspondientes a la condición<br>de IVA del receptor. Se agrega el código de error<br>10244 en la validación de dicho método.<br>A partir del 6 de abril de 2025 podrá enviarse de forma<br>opcional el campo Condición Frente al IVA del recep-<br>tor, hasta tanto entre en vigencia su obligatoriedad re-<br>glamentada por la Resolución General N°5616, en<br>cuyo momento pasará a rechazar la emisión de com-<br>probantes sin este dato.|
|---|---|---|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0014-00.png)


|4.1|01/12/2025|SDG SIT/DIF|Adecuaciones para el reemplazo de comprobantes cla-<br>se M.<br>Se modifica el método FEParamGetCondicionIvaRe-<br>ceptor<br>También modifica la descripción de los siguientes códi-<br>gos de error / observación: 814, 815, 1444, 1516,<br>10000, 10007, 10012, 10013, 10017, 10061, 10063,<br>10149, 10217, 10234, 10244.|
|---|---|---|---|
|4.2|01/02/2026|SDG SIT/DIF|Se agregan validaciones al modulo de alertas y moni-<br>toreo en la emisión de comprobantes.<br>Para CAE, se dan de alta los siguientes códigos:<br>10247, 10248, 10249<br>Para CAEA, se dan de alta los siguientes códigos: 827,<br>828, 829.|
|4.3|01/06/2026|SDG SIT/DIF|Adecuaciones para la estructura de opcionales de los<br>comprobantes tipo 63 y 64. Se agregan los siguientes<br>códigos de validación para la modalidad CAEA: 1517,<br>1518, 1519, 1520, 1521, 1522, 1523, 1524, 1525,<br>1526.<br>También se modifican los siguientes códigos: Para<br>CAE:10068 y para CAEA: 700, 807, 1426, 15000.<br>Por último el código 15001 quedará en desuso.|
|4.4|01/07/2026|SDG SIT/DIF|Adecuaciones para la emisión de comprobantes por<br>Entidades Financieras y Seguros, en cumplimiento<br>con la RG 5866. Para la modalidad CAE se agregó<br>el código de validación 10251.|
|4.5|02/07/2026|SDG SIT/DIF|Para entidades financieras se agrega tipo de docu-<br>mento receptor "31 - Fondo Común de Inversiones<br>CNV". Para la modalidad CAE se agregan los siguien-<br>tes códigos de validación 10270,10271 y 10272.|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0015-00.png)


|4.6|01/08/2026|SDG SIT/DIF|En cumplimiento con la RG 5782, la cual establece<br>cambios en la modalidad de Código de Autorización<br>Electrónico Anticipado (CAEA), se implementarán las<br>siguientes modificaciones:<br><br>Cambio de condición<br>: Todos los puntos de<br>venta CAEA pasarán a ser considerados como<br>Contingencia.<br><br>Vinculación de domicilio<br>: Los puntos de venta<br>CAEA deberán estar asociados a un domicilio<br>de factura electrónica (CAE o Controlador<br>Fiscal de nueva generación).<br><br>Obligatoriedad de campos<br>: El campo<br>CbteFchHsGen pasará a ser de integración<br>obligatoria.<br>Para tal fin se modifican los códigos: 15014.<br>También se agregan los siguientes nuevos códigos:<br>15016, 15017.|
|---|---|---|---|
|4.7|01/09/2026|SDG SIT/DIF|En cumplimiento con la RG 4291, se implementan ade-<br>cuaciones necesarias para la emisión de comproban-<br>tes de Seguros de Caución desde el servicio WSFEv1.<br>Por este motivo se dan de alta los siguientes nuevos<br>códigos de validación: 10273, 10274, 10275, 10276,<br>10277, 10278, 10279, 10280, 10281 y 10282. Asimis-<br>mo se modifica el código 10054 existente.<br>Se agregan las validaciones para los tipo de compro-<br>bantes B cuyo receptor sea Sujeto No Categorizado.<br>Se agregan los códigos 10283 para CAE y 1527 para<br>CAEA; y se modifican los códigos existentes 10067 y<br>1425 para CAE y CAEA respectivamente.<br>También se mejora la funcionalidad de alerta y monito-<br>reo, agregando las validaciones 10284 para CAE y<br>1528 para CAEA.|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0016-00.png)


### **Contenido** 

|INTRODUCCIÓN.................................................................................................................................................17|
|---|
|ALCANCE.........................................................................................................................................................17|
|AUTENTICACIÓN...............................................................................................................................................17|
|ESTRUCTURA GENERAL DEL MENSAJE DERESPUESTA(RESPONSE)...............................................................................17|
|TRATAMIENTO DE ERRORES EN ELWS...................................................................................................................18<br>|
|TRATAMIENTO DE EVENTOS.................................................................................................................................19<br>|
|DIRECCIÓNURL...............................................................................................................................................20|
|CANALES DEATENCIÓN......................................................................................................................................20|
|SITIOS DECONSULTA..........................................................................................................................................20|
|WSDENEGOCIO..............................................................................................................................................22|
|OPERACIONES..................................................................................................................................................22|
|MÉTODO DE AUTORIZACIÓN DE COMPROBANTES ELECTRÓNICOS PORCAE (FECAESOLICITAR).......................................23|
|DIRECCIÓNURL (HOMOLOGACIÓN)....................................................................................................................23|
|MENSAJE DE SOLICITUD.....................................................................................................................................23|
|MENSAJE DE RESPUESTA....................................................................................................................................34|
|VALIDACIONES Y ERRORES..................................................................................................................................37|
|OPERATORIA ANTE ERRORES...............................................................................................................................71|
|EJEMPLOS........................................................................................................................................................72<br>|
|MÉTODO DE OBTENCIÓN DECAEA (FECAEASOLICITAR).........................................................................................85|
|DIRECCIÓNURL (HOMOLOGACIÓN)....................................................................................................................85|
|MENSAJE DE SOLICITUD.....................................................................................................................................85|
|MENSAJE DE RESPUESTA....................................................................................................................................86|
|VALIDACIONES Y ERRORES..................................................................................................................................88|
|EJEMPLO SINOBSERVACIONES:...........................................................................................................................89|
|EJEMPLO CON OBSERVACIONES:..........................................................................................................................90|
|MÉTODO DE CONSULTA DECAEA (FECAEACONSULTAR)........................................................................................91|
|DIRECCIÓNURL (HOMOLOGACIÓN)....................................................................................................................91|
|MENSAJE DE SOLICITUD.....................................................................................................................................91|
|MENSAJE DE RESPUESTA....................................................................................................................................92|
|VALIDACIONES,ACCIONES Y ERRORES...................................................................................................................94|
|EJEMPLO:........................................................................................................................................................94|
|RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DETIPOS DE COMPROBANTE(FEPARAMGETTIPOSCBTE).............95|
|DIRECCIÓNURL (HOMOLOGACIÓN)....................................................................................................................95|
|MENSAJE DE SOLICITUD.....................................................................................................................................95|
|MENSAJE DE RESPUESTA....................................................................................................................................96|
|RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DETIPOS DECONCEPTOS(FEPARAMGETTIPOSCONCEPTO).........97|
|ESTE MÉTODO DEVUELVE LOS TIPOS DE CONCEPTOS POSIBLES EN ESTEWS.................................................................97|
|DIRECCIÓNURL (HOMOLOGACIÓN)....................................................................................................................97|
|MENSAJE DE SOLICITUD.....................................................................................................................................97|
|MENSAJE DE RESPUESTA....................................................................................................................................98|
|RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DETIPOS DEDOCUMENTOS(FEPARAMGETTIPOSDOC)..............99|
|DIRECCIÓNURL (HOMOLOGACIÓN)....................................................................................................................99|
|MENSAJE DE SOLICITUD.....................................................................................................................................99|
|MENSAJE DE RESPUESTA..................................................................................................................................100|
|RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DETIPOS DEALÍCUOTAS(FEPARAMGETTIPOSIVA)...................101|
|DIRECCIÓNURL (HOMOLOGACIÓN)..................................................................................................................101|
|MENSAJE DE SOLICITUD...................................................................................................................................102|
|MENSAJE DE RESPUESTA..................................................................................................................................102|
|RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DETIPOS DEMONEDAS(FEPARAMGETTIPOSMONEDAS)..........103|
|DIRECCIÓNURL (HOMOLOGACIÓN)..................................................................................................................104|
|MENSAJE DE SOLICITUD...................................................................................................................................104|
|MENSAJE DE RESPUESTA..................................................................................................................................104|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0017-00.png)


RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DE TIPOS DE DATOS OPCIONALES (FEPARAMGETTIPOSOPCIONAL) 

|....................................................................................................................................................................106<br>|
|---|
|DIRECCIÓNURL (HOMOLOGACIÓN)..................................................................................................................106|
|MENSAJE DE SOLICITUD...................................................................................................................................106|
|MENSAJE DE RESPUESTA..................................................................................................................................106<br>|
|RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DETIPOS DETRIBUTOS(FEPARAMGETTIPOSTRIBUTOS)............108<br>|
|DIRECCIÓNURL (HOMOLOGACIÓN)..................................................................................................................108|
|MENSAJE DE SOLICITUD...................................................................................................................................108|
|MENSAJE DE RESPUESTA..................................................................................................................................109|
|RECUPERADOR DE LOS PUNTOS DE VENTA ASIGNADOS AFACTURACIÓNELECTRÓNICA QUE SOPORTENCAEYCAEAVÍAWEB|
|SERVICES(FEPARAMGETPTOSVENTA)................................................................................................................110|
|DIRECCIÓNURL (HOMOLOGACIÓN)..................................................................................................................110|
|MENSAJE DE SOLICITUD...................................................................................................................................110|
|MENSAJE DE RESPUESTA..................................................................................................................................111|
|RECUPERADOR DE COTIZACIÓN DE MONEDA(FEPARAMGETCOTIZACION).................................................................112|
|DIRECCIÓNURL (HOMOLOGACIÓN)..................................................................................................................113|
|MENSAJE DE SOLICITUD...................................................................................................................................113|
|MENSAJE DE RESPUESTA..................................................................................................................................113|
|VALIDACIONES Y ERRORES................................................................................................................................115|
|MÉTODO PARA INFORMARCAEASIN MOVIMIENTO(FECAEASINMOVIMIENTOINFORMAR)........................................115|
|DIRECCIÓNURL (HOMOLOGACIÓN)..................................................................................................................116|
|MENSAJE DE SOLICITUD...................................................................................................................................116|
|MENSAJE DE RESPUESTA..................................................................................................................................116|
|VALIDACIONES Y ERRORES................................................................................................................................118|
|MÉTODODUMMY PARA VERIFICACIÓN DE FUNCIONAMIENTO DE INFRAESTRUCTURA(FEDUMMY)................................118|
|DIRECCIÓNURL (HOMOLOGACIÓN)..................................................................................................................118|
|MENSAJE DE SOLICITUD...................................................................................................................................119|
|MENSAJE DE RESPUESTA..................................................................................................................................119|
|RECUPERADOR DE ULTIMO VALOR DE COMPROBANTE REGISTRADO(FECOMPULTIMOAUTORIZADO)..............................119<br>|
|RETORNA EL ULTIMO COMPROBANTE AUTORIZADO PARA EL TIPO DE COMPROBANTE/CUIT/PUNTO DE VENTA INGRESADO/|
|TIPO DEEMISIÓN............................................................................................................................................119<br>|
|DIRECCIÓNURL (HOMOLOGACIÓN)..................................................................................................................120|
|MENSAJE DE SOLICITUD...................................................................................................................................120|
|MENSAJE DE RESPUESTA..................................................................................................................................120|
|VALIDACIONES,ACCIONES Y ERRORES.................................................................................................................122|
|RECUPERADOR DE CANTIDAD MÁXIMA DE REGISTROSFECAESOLICITAR/ FECAEAREGINFORMATIVO<br>|
|(FECOMPTOTXREQUEST).................................................................................................................................122|
|DIRECCIÓNURL (HOMOLOGACIÓN)..................................................................................................................122|
|MENSAJE DE SOLICITUD...................................................................................................................................122|
|MENSAJE DE RESPUESTA..................................................................................................................................123|
|MÉTODO PARA INFORMAR COMPROBANTES EMITIDOS CONCAEA (FECAEAREGINFORMATIVO)..................................124|
|DIRECCIÓNURL (HOMOLOGACIÓN)..................................................................................................................124|
|MENSAJE DE SOLICITUD...................................................................................................................................124|
|MENSAJE DE RESPUESTA..................................................................................................................................131|
|VALIDACIONES Y ERRORES................................................................................................................................133|
|OPERATORIA ANTE ERRORES.............................................................................................................................157|
|OPERATORIA ANTE ERRORES, EJEMPLOS..............................................................................................................158|
|MÉTODO PARA CONSULTARCAEASIN MOVIMIENTO(FECAEASINMOVIMIENTOCONSULTAR)......................................178|
|DIRECCIÓNURL (HOMOLOGACIÓN)..................................................................................................................178|
|MENSAJE DE SOLICITUD...................................................................................................................................178|
|MENSAJE DE RESPUESTA..................................................................................................................................179|
|VALIDACIONES Y ERRORES................................................................................................................................181|
|MÉTODO PARA CONSULTARCOMPROBANTESEMITIDOS Y SU CÓDIGO(FECOMPCONSULTAR).......................................181|
|DIRECCIÓNURL (HOMOLOGACIÓN)..................................................................................................................181|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0018-00.png)


|MENSAJE DE SOLICITUD...................................................................................................................................181|
|---|
|MENSAJE DE RESPUESTA..................................................................................................................................182|
|VALIDACIONES Y ERRORES................................................................................................................................185|
|EJEMPLO.......................................................................................................................................................185|
|MÉTODO PARA CONSULTAR VALORES REFERENCIALES DE CÓDIGOS DE PAÍSES(FEPARAMGETTIPOSPAISES)......................187|
|DIRECCIÓNURL (HOMOLOGACIÓN)..................................................................................................................187|
|MENSAJE DE SOLICITUD...................................................................................................................................187|
|MENSAJE DE RESPUESTA..................................................................................................................................187|
|MÉTODO PARA CONSULTAR LAS ACTIVIDADES(FEPARAMGETACTIVIDADES)...............................................................188|
|DIRECCIÓNURL (HOMOLOGACIÓN)..................................................................................................................188|
|MENSAJE DE SOLICITUD...................................................................................................................................189|
|MENSAJE DE RESPUESTA..................................................................................................................................189|
|MÉTODO PARA CONSULTAR VALORES REFERENCIALES DE LOS IDENTIFICADORES DE LA CONDICIÓN FRENTE ALIVADEL<br>RECEPTOR(FEPARAMGETCONDICIONIVARECEPTOR).............................................................................................190|
|DIRECCIÓNURL (HOMOLOGACIÓN)..................................................................................................................190|
|MENSAJE DE SOLICITUD...................................................................................................................................191|
|MENSAJE DE RESPUESTA..................................................................................................................................191|
|VALIDACIONES Y ERRORES................................................................................................................................192|
|MARGEN DE ERROR MEDIANTE(ERRORABSOLUTO YERRORRELATIVO)...................................................................193|
|**ANEXO..............................................................................................................................................194**|
|CONDICIÓNFRENTE ALIVADEL RECEPTOR..........................................................................................................195|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0019-00.png)


## **Introducción** 

Este documento está dirigido a quienes tengan que desarrollar el software cliente consumidor de los WebServices correspondientes al servicio de Facturación Electrónica  - RG 4291. 

#### **Alcance** 

Este documento brinda las especificaciones técnicas para desarrollar el cliente de WebServices para usar el Wsfev1. Debe complementarse con los documentos relativos a: “Servicio de Autenticación y Autorización y Establecimiento del canal de comunicación” y Resoluciones Generales involucradas. 

#### **Autenticación** 

Para utilizar cualquiera de los métodos disponibles en el presente WS es necesario un Ticket de Acceso provisto por el WS de Autenticación y Autorización (WSAA). 

Recordar que para consumir el WS de Autenticación y Autorización WSAA es necesario obtener previamente un certificado digital desde clave fiscal y asociarlo al ws de negocio **"Facturación Electrónica"** . 

Al momento de solicitar un Ticket de Acceso por medio del WS de Autenticación y Autorización  WSAA tener en cuenta que debe enviar el tag service con el valor "wsfe" y que la duración del mismo es de 12 hs. 

Para más información deberá redirigirse a los manuales www.arca.gob.ar/ws. 

#### **Estructura general del mensaje de Respuesta (response)** 

Los mensajes de respuesta que se transmiten tienen implementado el subelemento FEHeaderInfo contenido en el elemento opcional Header, que se contempla en la estructura SOAP. En este webservice se utiliza para brindar información contextual relacionada con el proceso del mensaje. El procesamiento de dicha información no es obligatoria en los respectivos clientes, pero contribuye con información contextual de procesamiento que es de utilidad ante posibles eventualidades. 

Ejemplo de mensaje de respuesta en el ambiente de Testing 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"> 

**<soap:Header>** 

**<FEHeaderInfo xmlns="http://ar.gov.afip.dif.FEV1/"> <ambiente>Homologacion - Clo</ambiente>** 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0020-00.png)


**<fecha>2018-09-13T12:43:28.2091828-03:00</fecha> <id>1.0.2.0</id> </FEHeaderInfo> </soap:Header>** <soap:Body> </soap:Body> </soap:Envelope> 

Ejemplo de mensaje de respuesta en el ambiente de Producción 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"> 

**<soap:Header> <FEHeaderInfo xmlns="http://ar.gov.afip.dif.FEV1/"> <ambiente>Produccion - Pto</ambiente> <fecha>2018-09-13T12:43:28.2091828-03:00</fecha> <id>1.0.2.0</id> </FEHeaderInfo> </soap:Header>** 

<soap:Body> </soap:Body> </soap:Envelope> 

#### **Tratamiento de errores en el WS** 

El tratamiento de errores en todos los servicios se realizará de la siguiente manera: 

```
  <Errors>
        <Err>
          <Code>int</Code>
          <Msg>string</Msg>
        </Err>
        <Err>
          <Code>int</Code>
          <Msg>string</Msg>
                </Err>
  </Errors>
```

Dónde: 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0021-01.png)


|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Errors|Array de objeto. Err Información correspondiente a errores|N|
|Code|Código de error|S|
|Msg|Mensaje descriptivo del   error|S|



Para errores internos de infraestructura, los errores se devuelven en la misma estructura (Errors). Los códigos de error son: 

|**Código de error**|**Causa**|
|---|---|
|**500**|Error interno de aplicación.|
|**501**|Error interno de base de datos.|
|**502**|Error interno de base de datos -  Autorizador CAE / Régimen CAEA –<br>Transacción Activa|
|**600**|No se corresponden  token y firma. Usuario no autorizado  a realizar esta<br>operación|
|**601**|CUIT  representada no incluida en  token.|
|**602**|No existen datos en nuestros registros.|



#### **Tratamiento de eventos** 

El tratamiento de eventos en todos los servicios se realizará de la siguiente manera: 

|`<Events>`|
|---|
|`<Evt>`<br>`<Code>`**`int`**`</Code>`|
|`<Msg>`**`string`**`</Msg>`<br>`</Evt>`|
|`<Evt>`|
|`<Code>`**`int`**`</Code>`|
|`<Msg>`**`string`**`</Msg>`|
|`</Evt>`|
|`</Events>`|



Dónde: 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0022-00.png)


|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Events|Array de objeto. Evt Información correspondiente al<br>mensaje|N|
|Code|Código de evento|S|
|Msg|Detalla el evento que se desea comunicar|S|



#### **Dirección URL** 

Este servicio se llama en Homologación desde: 

<u>https://wswhomo.afp.gov.ar/wsfev1/service.asmxi</u> 

Para visualizar el WSDL en Homologación: 

<u>https://wswhomo.afp.gov.ar/wsfev1/service.asmx?WSDLi</u> 

Este servicio se llama en Producción desde: 

<u>https://servicios1.afip.gov.ar/wsfev1/service.asmx</u> 

Para visualizar el WSDL en Producción: 

<u>https://servicios1.afip.gov.ar/wsfev1/service.asmx?WSDL</u> 

#### **Canales de Atención** 

Consultas sobre el ambiente de **homologación** : 

- Acerca de certificados y accesos, consultar sitio http://www.arca.gob.ar/ws/ 

- Sobre aspectos funcionales del Web Services: wsfev1@arca.gov.ar 

Consultas sobre el ambiente de **producción** : 

- <u>sri@arca.gov.ar</u> 

Consultas sobre normativa: 

- facturaelectronica@arca.gov.ar 

#### **Sitios de Consulta** 

##### <u>Biblioteca Electrónica</u> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0023-00.png)


ABC – Consultas y Respuestas Frecuentes sobre: 

   - <u>Funcionalidades del WS</u> 

   - <u>Normativa, Aplicativos y Sistemas. Opción Facturación y Registración</u> 

- <u>Documentación de Ayuda</u> 

   - <u>http://www.afip.gob.ar/fe/ayuda.asp</u> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0024-00.png)


## **WS de Negocio** 

#### **Operaciones** 

- 2.4.1 Operaciones a realizar según la RG de aplicación. 

- Para “CAE – RG 4291” aplican los siguientes métodos: 

   - Método  de autorización de comprobantes electrónicos por  CAE (FECAESolicitar) 

- 1 Para “CAEA – RG 4291” aplican los siguientes métodos: 

   - Método  de obtención de CAEA (FECAEASolicitar) 

   - Método  de consulta de CAEA (FECAEAConsultar) 

   - Método  para informar CAEA sin movimiento (FECAEASinMovimientoInformar) 

   - Método para informar comprobantes emitidos con  CAEA (FECAEARegInformativo) 

   - Método  para consultar CAEA sin movimiento (FECAEASinMovimientoConsultar) 

- 2 Para ambos: 

   - Recuperador de valores referenciales de códigos de Tipos de comprobante (FEParamGetTiposCbte) 

   - Recuperador de valores referenciales de códigos de Tipos de Conceptos (FEParamGetTiposConcepto) 

   - Recuperador de valores referenciales de códigos de Tipos de Documentos (FEParamGetTiposDoc) 

   - Recuperador de valores referenciales de códigos de Tipos de Alícuotas (FEParamGetTiposIva) 

   - Recuperador de valores referenciales de códigos de Tipos de Monedas (FEParamGetTiposMonedas) 

   - Recuperador de valores referenciales de códigos de Tipos de datos Opcionales (FEParamGetTiposOpcional) 

   - Recuperador de valores referenciales de códigos de Tipos de Tributos (FEParamGetTiposTributos) 

   - Recuperador de los puntos de venta asignados a Facturación Electrónica que soporten CAE y CAEA vía Web Services (FEParamGetPtosVenta) 

   - Recuperador de cotización de moneda (FEParamGetCotizacion) 

   - Método Dummy para verificación de funcionamiento de infraestructura (FEDummy) 

   - Recuperador de ultimo valor de comprobante registrado (FECompUltimoAutorizado) 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0025-00.png)


- Recuperador de cantidad máxima de registros FECAESolicitar / FECAEARegInformativo  (FECompTotXRequest) 

- Método  para consultar Comprobantes Emitidos y su código (FECompConsultar) 

- Método  para consultar las actividades vigentes del emisor (FEParamGetActividades) 

Un contribuyente sólo necesita implementar un cliente para los métodos del WS correspondientes a la RG por la cual esté alcanzado. Por ejemplo, si optó por CAEA no es necesario que implemente soporte para los métodos FEParamGetPtosVenta. 

#### **Método  de autorización de comprobantes electrónicos por  CAE (FECAESolicitar)** 

El cliente envía la información del comprobante/lote que desea autorizar mediante un requerimiento el cual es atendido por WSFEv1 pudiendo producirse las siguientes situaciones: 

- Supere todas las validaciones, el comprobante es aprobado, se asigna el CAE y su respectiva fecha de vencimiento, 

- No supera alguna de las validaciones no excluyentes, el comprobante es aprobado con observaciones, se le asigna el CAE con la fecha de vencimiento, 

- No supere alguna de las validaciones excluyentes, el comprobante no es aprobado y la solicitud es rechazada. 

Cabe aclarar que las validaciones excluyentes son aquellas que en el caso de no ser superadas provocan un rechazo y las validaciones no excluyentes aprueban la solicitud pero con observaciones. 

##### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

<u>https://wswhomo.afip.gov.ar/wsfev1/service.asmx?op= FECAESolicitar</u> 

##### **Mensaje de solicitud** 

Recibe la información de un comprobante o lote de comprobantes. 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
       <ar:FECAESolicitar>
       <ar:Auth>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0026-00.png)


```
          <ar:Token>string</ar:Token>
            <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
         <ar:FeCAEReq>
            <ar:FeCabReq>
               <ar:CantReg>int</ar:CantReg>
               <ar:PtoVta>int</ar:PtoVta>
               <ar:CbteTipo>int</ar:CbteTipo>
            </ar:FeCabReq>
            <ar:FeDetReq>
               <ar:FECAEDetRequest>
                  <ar:Concepto>int</ar:Concepto>
                  <ar:DocTipo>int</ar:DocTipo>
                  <ar:DocNro>long</ar:DocNro>
                  <ar:CbteDesde>long</ar:CbteDesde>
                  <ar:CbteHasta>long</ar:CbteHasta>
                  <ar:CbteFch>string</ar:CbteFch>
                  <ar:ImpTotal>double</ar:ImpTotal>
                  <ar:ImpTotConc>double</ar:ImpTotConc>
                  <ar:ImpNeto>double</ar:ImpNeto>
                  <ar:ImpOpEx>double</ar:ImpOpEx>
                  <ar:ImpTrib>double</ar:ImpTrib>
                  <ar:ImpIVA>double</ar:ImpIVA>
                  <ar:FchServDesde>string</ar:FchServDesde>
                  <ar:FchServHasta>string</ar:FchServHasta>
                  <ar:FchVtoPago>string</ar:FchVtoPago>
                  <ar:MonId>string</ar:MonId>
                  <ar:MonCotiz>double</ar:MonCotiz>
                  <ar:CanMisMonExt>string</ar:CanMisMonExt>
                  <ar:CondicionIVAReceptorId>int</ar:CondicionIVAReceptorId>
                  <ar:CbtesAsoc>
                     <ar:CbteAsoc>
                        <ar:Tipo>short</ar:Tipo>
                        <ar:PtoVta>int</ar:PtoVta>
                        <ar:Nro>Long</ar:Nro>
                        <ar:Cuit>String</ar:Cuit>
                        <ar:CbteFch>String</ar:CbteFch>
                     </ar:CbteAsoc>
                  </ar:CbtesAsoc>
                  <ar:Tributos>
                     <ar:Tributo>
                        <ar:Id>short</ar:Id>
                        <ar:Desc>string</ar:Desc>
                        <ar:BaseImp>double</ar:BaseImp>
                        <ar:Alic>double</ar:Alic>
                        <ar:Importe>double</ar:Importe>
                     </ar:Tributo>
                  </ar:Tributos>
                  <ar:Iva>
                     <ar:AlicIva>
                        <ar:Id>short</ar:Id>
                        <ar:BaseImp>double</ar:BaseImp>
                        <ar:Importe>double</ar:Importe>
                     </ar:AlicIva>
                  </ar:Iva>
                  <ar:Opcionales>
                     <ar:Opcional>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0027-00.png)


```
                        <ar:Id>string</ar:Id>
                        <ar:Valor>string</ar:Valor>
                     </ar:Opcional>
                  </ar:Opcionales>
                  <ar:Compradores>
                     <ar:Comprador>
                        <ar:DocTipo>int</ar:DocTipo>
                        <ar:DocNro>Long</ar:DocNro>
                        <ar:Porcentaje>double</ar:Porcentaje>
                     </ar:Comprador>
                  </ar:Compradores>
                  <ar:PeriodoAsoc>
                     <ar:FchDesde>string</ar:FchDesde>
                     <ar:FchHasta>string</ar:FchHasta>
                  </ar:PeriodoAsoc>
                  <ar:Actividades>
                     <ar:Actividad>
                        <ar:Id>Long</ar:Id>
                     </ar:Actividad>
                  </ar:Actividades>
               </ar:FECAEDetRequest>
            </ar:FeDetReq>
         </ar:FeCAEReq>
      </ar:FECAESolicitar>
   </soapenv:Body>
</soapenv:Envelope>
```

Dónde: 

|**Campo**|**Detalle**<br>i i|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign y Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|FeCAEReq|Información del comprobante o lote de comprobantes de<br>ingreso. Contiene los datos de FeCabReq y FeDetReq|S|
|FeCabReq|Información de la cabecera del comprobante o lote de<br>comprobantes de ingreso|S|
|FeDetReq|Información del detalle del comprobante o lote de<br>comprobantes de ingreso|S|



**FeCabReq** : La cabecera del comprobante o lote de comprobantes de ingreso está compuesta por los siguientes campos: 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0028-00.png)


|**Campo**|**Tipo**|**Detalle**<br>i|**Obligatorio**|
|---|---|---|---|
|CantReg|Int (4)|Cantidad de registros del detalle del<br>comprobante o lote de comprobantes de ingreso|S|
|CbteTipo|Int (3)|Tipo de comprobante que se está informando.  Si<br>se informa más de un comprobante, todos deben<br>ser del mismo tipo.|S|
|PtoVta|Int (5)|Punto de Venta del comprobante que se está<br>informando. Si se informa más de un<br>comprobante, todos deben corresponder al<br>mismo punto de venta.|S|



**FeDetReq:** El detalle del comprobante o lote de comprobantes de ingreso está compuesto por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Concepto|Int(2)|Concepto del Comprobante. Valores<br>permitidos:<br>1 Productos<br>2 Servicios<br>3 Productos y Servicios|S|
|DocTipo|Int (2)|Código de documento identificatorio del<br>comprador|S|
|DocNro|Long (11)|Nro.  De identificación del comprador|S|
|CbteDesde|Long (8)|Nro. De comprobante desde<br>Rango 1- 99999999|S|
|CbteHasta|Long (8)|Nro. De comprobante registrado hasta<br>Rango 1- 99999999|S|
|CbteFch|String (8)|Fecha del comprobante (yyyymmdd). Para<br>concepto igual a 1, la fecha de emisión del<br>comprobante puede ser hasta 5 días<br>anteriores o posteriores respecto de la fecha<br>de generación: La misma no podrá exceder el<br>mes de presentación. Si se indica Concepto<br>igual a 2 ó 3 puede ser hasta 10 días<br>anteriores o posteriores a la fecha de<br>generación. Si no se envía la fecha del<br>comprobante se asignará la fecha de proceso.<br>Para comprobantes del tipo MiPyMEs(FCE)|N|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0029-00.png)


|**Campo**|**Tipo**|**Detalle**<br>del tipo Factura, la fecha de emisión del<br>comprobante debe ser desde 5 días<br>anteriores y hasta 1 día posterior respecto de<br>la fecha de generación. Para notas de débito y<br>crédito es hasta 5 dias anteriores y tiene que<br>ser posterior o igual a la fecha del<br>comprobante asociado.|**Obligatorio**|
|---|---|---|---|
|ImpTotal|Double<br>(13+2)|Importe  total  del  comprobante, Debe ser<br>igual a Importe neto no gravado + Importe<br>exento + Importe neto gravado + todos los<br>campos de IVA  al XX% + Importe de tributos.|S|
|ImpTotConc|Double<br>(13+2)|Importe neto no gravado.<br>Debe ser menor o igual a Importe total y no<br>puede ser menor a cero.<br>No puede ser mayor al Importe total de la<br>operación ni menor a cero (0).<br>Para comprobantes tipo C debe ser igual a<br>cero (0).<br>Para comprobantes tipo Bienes Usados –<br>Emisor Monotributista este campo<br>corresponde al importe subtotal.|S|
|ImpNeto|Double<br>(13+2)|Importe neto  gravado. Debe ser menor o<br>igual a Importe total y no puede ser menor a<br>cero. Para comprobantes tipo C este campo<br>corresponde al Importe del Sub Total.<br>Para comprobantes tipo Bienes Usados –<br>Emisor Monotributista no debe informarse o<br>debe ser igual a cero (0).|S|
|ImpOpEx|Double<br>(13+2)|Importe exento. Debe ser menor o igual a<br>Importe total y no puede ser menor a cero.<br>Para comprobantes tipo C debe ser igual a<br>cero (0).<br>Para comprobantes tipo Bienes Usados –<br>Emisor Monotributista no debe informarse o<br>debe ser igual a cero (0).|S|
|ImpIVA|Double<br>(13+2)|Suma de los importes del  array de IVA.<br>Para comprobantes tipo C debe ser igual a<br>cero (0).<br>Para comprobantes tipo Bienes Usados –<br>Emisor Monotributista no debe informarse o|S|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0030-00.png)


|**Campo**|**Tipo**|**Detalle**<br>debe ser igual a cero (0).|**Obligatorio**|
|---|---|---|---|
|ImpTrib|Double<br>(13+2)|Suma de los importes del  array de tributos|S|
|FchServDesde|String (8)|Fecha de inicio  del abono para el  servicio a<br>facturar. Dato  obligatorio  para concepto  2 o<br>3 (Servicios / Productos y Servicios). Formato<br>yyyymmdd|N|
|FchServHasta|String (8)|Fecha de fin del abono para el  servicio a<br>facturar. Dato  obligatorio  para concepto  2 o<br>3 (Servicios / Productos y Servicios). Formato<br>yyyymmdd. FchServHasta no puede ser menor<br>a FchServDesde|N|
|FchVtoPago|String (8)|Fecha de vencimiento  del  pago servicio a<br>facturar. Dato  obligatorio  para concepto  2 o<br>3 (Servicios / Productos y Servicios) o Facturas<br>del tipo MiPyMEs (FCE). Formato  yyyymmdd.<br>Debe ser igual o posterior a la fecha del<br>comprobante.|N|
|MonId|String (3)|Código  de moneda del  comprobante.<br>Consultar método  FEParamGetTiposMonedas<br>para valores posibles|S|
|MonCotiz|Double<br>(4+6)|Cotización de la moneda informada. Para PES,<br>pesos  argentinos  la misma debe ser 1. De<br>informar el campo, el mismo no puede quedar<br>vacío.|N|
|CanMisMonExt|String (1)|Marca que identifica si el comprobante se<br>cancela en misma moneda del comprobante<br>(moneda extranjera). Valores posibles S o N.|N|
|||Condición Frente al IVA del receptor.<br>Consultar método<br>“FEParamGetCondicionIvaReceptor”||
|CondicionIVARece<br>ptorId|Int (2)|Campo Condición Frente al IVA del receptor<br>resultará obligatorio conforme lo<br>reglamentado por la Resolución General N°<br>5616. Si el valor informado no es valido, para<br>CAE rechazará y en CAEA observará. Si el valor<br>no existe rechazará en ambos casos.|N|
|CbtesAsoc<br>Tributos|Array<br>Array|Array para informar los comprobantes<br>asociados <CbteAsoc><br>Array para informar los tributos asociados a|N<br>N|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0031-00.png)


|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|||un comprobante <Tributo>.||
|IVA|Array|Array para informar las alícuotas y sus<br>importes asociados a un comprobante<br><AlicIva>.<br>Para comprobantes tipo C y Bienes Usados –<br>Emisor Monotributista no debe informar el<br>array.|N|
|Opcionales|Array|Array  de campos  auxiliares. Reservado  usos<br>futuros <Opcional>.  Adicionales por R.G.|N|
|Compradores|Comprador|Array para informar los múltiples<br>compradores.|N|
|PeriodoAsoc|Periodo|Estructura compuesta por la fecha desde y la<br>fecha hasta del periodo que se quiere<br>identificar|N|
|Actividades|Actividad|Array para informar las actividades asociadas<br>a un comprobante.|N|



**CbtesAsoc** : Detalle de los comprobantes relacionados con el comprobante que se solicita autorizar (array). 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Tipo|Int (3)|Código de tipo de comprobante. Consul-<br>tar método FEParamGetTiposCbte.|S|
|PtoVta|Int (5)|Punto  de venta del comprobante asocia-<br>do|S|
|Nro|Long (8)|Numero de comprobante asociado|S|
|Cuit|String(11)|Cuit emisor del comprobante asociado|N|
|CbteFch|String(8)|Fecha del comprobante asociado|N|



**Tributos** : Detalle de tributos relacionados con el  comprobante que se solicita autorizar (array). 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Int (2)|Código  tributo según método<br>FEParamGetTiposTributos|S|
|Desc|String (80)|Descripción del  tributo.|N|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0032-00.png)


|BaseImp|Double (13+2)|Base imponible para la determinación del<br>tributo|S|
|---|---|---|---|
|Alic|Double (3+2)|Alícuota|S|
|Importe|Double (13+2)|Importe del  tributo|S|



**IVA** : Detalle de alícuotas relacionadas con el comprobante que se solicita autorizar <u>(array).</u> 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Int (2)|Código  de tipo de iva. Consultar método|S|
|||FEParamGetTiposIva||
|BaseImp|Double (13+2)|Base imponible para la determinación de la<br>alícuota.|S|
|Importe|Double (13+2)|Importe|S|



**Opcionales:** Campos auxiliares (array).  Adicionales por R.G. 

Los datos opcionales sólo deberán ser incluidos si el emisor pertenece al conjunto de emisores habilitados a informar opcionales. En ese caso podrá incluir el o los datos opcionales que correspondan, especificando el identificador de dato opcional de acuerdo a la situación del emisor. El listado de tipos de datos opcionales se puede consultar con el método FEParamGetTiposOpcional. 

Ejemplo: si el emisor está incluido en el “Régimen de Promoción Industrial”, deberá incluir un array de opcionales con un registro como el sig. 

<ar:Opcionales> 

<ar:Opcional> 

<ar:Id>2</ar:Id> 

<ar:Valor>12345678</ar:Valor> 

</ar:Opcional> 

</ar:Opcionales> 

Si el comprobante que intenta autorizar corresponde a Establecimientos de educación pública de gestión privada según Resolución General N° 3.368 deberá incluir un array de opcionales con registros como el siguiente ejemplo: 

<ar:Opcionales> 

<ar:Opcional> 

<ar:Id>10</ar:Id> 

<ar:Valor>1</ar:Valor> 

</ar:Opcional> 

<ar:Opcional> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0033-00.png)


<ar:Id>1011</ar:Id> 

<ar:Valor>80</ar:Valor> 

</ar:Opcional> 

<ar:Opcional> 

<ar:Id>1012</ar:Id> 

<ar:Valor>30000000007</ar:Valor> 

</ar:Opcional> 

</ar:Opcionales> 

Si el comprobante que intenta autorizar corresponde a Operaciones económicas vinculadas con bienes inmuebles según RG N° 2.820 deberá incluir un array de opcionales con un registro como el siguiente ejemplo: 

<ar:Opcionales> 

<ar:Opcional> 

<ar:Id>11</ar:Id> 

<ar:Valor>1</ar:Valor> 

</ar:Opcional> 

</ar:Opcionales> 

Si el comprobante que intenta autorizar corresponde a Locación temporaria de inmuebles con fines turísticos según RG N° 3.687 deberá incluir un array de opcionales con un registro como el siguiente ejemplo: 

<ar:Opcionales> 

<ar:Opcional> 

<ar:Id>12</ar:Id> 

<ar:Valor>1</ar:Valor> 

</ar:Opcional> 

</ar:Opcionales> 

Si el comprobante que intenta autorizar corresponde a Representantes de Modelos según RG N° 2.863 deberá incluir un array de opcionales con un registro como el siguiente ejemplo: 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0034-00.png)


<ar:Opcionales> 

<ar:Opcional> 

<ar:Id>13</ar:Id> <ar:Valor>1</ar:Valor> 

</ar:Opcional> 

</ar:Opcionales> 

Si el comprobante que intenta autorizar corresponde a Agencias de publicidad según RG N° 2.863 deberá incluir un array de opcionales con un registro como el siguiente ejemplo: 

<ar:Opcionales> 

<ar:Opcional> 

<ar:Id>14</ar:Id> <ar:Valor>1</ar:Valor> 

</ar:Opcional> 

</ar:Opcionales> 

Si el comprobante que intenta autorizar corresponde a Personas físicas que desarrollen actividad de modelaje  según RG N° 2.863 deberá incluir un array de opcionales con un registro como el siguiente ejemplo: 

<ar:Opcionales> 

<ar:Opcional> 

<ar:Id>15</ar:Id> 

<ar:Valor>1</ar:Valor> 

</ar:Opcional> 

</ar:Opcionales> 

Si el comprobante que intenta autorizar es del tipo B o C con locación de inmuebles destino "casa-habitación" facturación **directa** según RG N° 4004-E deberá incluir un array de opcionales con un registro como el siguiente ejemplo: 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0035-00.png)


<ar:Opcionales> 

<ar:Opcional> 

<ar:Id>17</ar:Id> <ar:Valor>2</ar:Valor> 

</ar:Opcional> 

</ar:Opcionales> 

Si el comprobante que intenta autorizar es del tipo B o C con locación de inmuebles destino "casa-habitación" facturación a través de **intermediario** según RG N° 4004-E deberá incluir un array de opcionales con un registro como el siguiente ejemplo: 

<ar:Opcionales> 

<ar:Opcional> 

<ar:Id>17</ar:Id> <ar:Valor>1</ar:Valor> 

</ar:Opcional> 

</ar:Opcionales> 

Si el comprobante que intenta autorizar es del tipo B o C con locación de inmuebles destino "casa-habitación" con facturación directa con cotitulares o indirecta con los datos de el/los  titular/es según RG N° 4004-E deberá incluir opcionales con al menos 2 registros como el siguiente ejemplo: 

<ar:Opcionales> 

<ar:Opcional> 

<ar:Id>1801</ar:Id> 

<ar:Valor>30000000007</ar:Valor> 

</ar:Opcional> 

<ar:Opcional> 

<ar:Id>1802</ar:Id> 

<ar:Valor>DENOMINACION EJEMPLO</ar:Valor> 

</ar:Opcional> 

</ar:Opcionales> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0036-00.png)


|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|String(4)|Código  de Opcional, consultar método|S|
|||FEParamGetTiposOpcional||
|Valor|String (250)|Valor|S|



**Comprador** : Detalle compradores vinculados al comprobante que se solicita autorizar <u>(array).</u> 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|DocTipo|Int (2)|Tipo de documento del comprador|S|
|DocNro|String (80)|Número de documento del comprador|S|
|Porcentaje|Double (2+2)|Porcentaje de titularidad que tiene el<br>comprador|S|



**Periodo** : Estructura que permite soportar un rango de fechas. 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|FchDesde|String(8)|Fecha correspondiente al inicio del perio-<br>do de los comprobantes que se quiere<br>identiricar|S|
|FchHasta|String(8)|Fecha correspondiente al fin del periodo<br>de los comprobantes que se quiere iden-<br>tificar|S|



**Actividad** : Detalle de la actividad relacionada con las actividades (array) que se indican en el comprobante a autorizar. 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Long (6)|Código  actividad según método<br>FEParamGetActividades|S|



##### **Mensaje de respuesta** 

Retorna la información del comprobante o lote de comprobantes de ingreso agregándole el CAE otorgado si el comprobante fue aprobado. Ante cualquier anomalía se retorna un array con errores detectados (Errors) o un array de observaciones según corresponda. 

```
<soap:Envelope xmlns:soap=”http://www.w3.org/2003/05/soap-envelope”
xmlns:ar=”http://ar.gov.afip.dif.fev1/”>
   <soap:Header/>
   <soap:Body>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0037-00.png)


```
      <FECAESolicitarResponse>
         <FECAESolicitarResult>
            <FeCabResp>
               <Cuit>long</Cuit>
               <PtoVta>int</PtoVta>
               <CbteTipo>int</CbteTipo>
               <FchProceso>string</FchProceso>
               <CantReg>int</CantReg>
               <Resultado>string</Resultado>
               <Reproceso>string</Reproceso >
            </FeCabResp>
            <FeDetResp>
               <FEDetResponse>
                  <Concepto>int</Concepto>
                  <DocTipo>int</DocTipo>
                  <DocNro>long</DocNro>
                  <CbteDesde>long</CbteDesde>
                  <CbteHasta>long</CbteHasta>
                  <Resultado>string</Resultado>
                  <CAE>string</CAE>
                  <CbteFch>string</CbteFch>
                  <CAEFchVto>string</CAEFchVto>
                  <Obs>
                     <Observaciones>
                        <Code>int</Code>
                        <Msg>string</Msg>
                     </Observaciones>
                  </Obs>
               </FEDetResponse>
            </FeDetResp>
            <Events>
               <Evt>
                  <Code>int</Code>
                  <Msg>string</Msg>
               </Evt>
            </Events>
            <Errors>
               <Err>
                  <Code>int</Code>
                  <Msg>string</Msg>
               </Err>
            </Errors>
         </FECAESolicitarResult>
      </FECAESolicitarResponse>
   </soap:Body>
</soap:Envelope>
```

Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
||Información del comprobante o lote de comprobantes de<br>i||
|FECAESolicitarResult|ingreso, conteniendo el CAE otorgado. Contiene los datos<br>de FeCabResp y FeDetResp, Errors y Events|S|
|FeCabResp|Información de la cabecera del comprobante o lote de<br>comprobantes de ingreso|S|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0038-00.png)


|FeDetResp|Información del detalle del comprobante o lote de<br>comprobantes de ingreso conteniendo el CAE otorgado|S|
|---|---|---|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



**FeCabResp:** La cabecera del comprobante o lote de comprobantes de ingreso estará compuesta por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Cuit|Long (11)|Cuit del contribuyente|S|
|PtoVta|Int (5)|Punto  de venta|S|
|CbteTipo|Int (3)|Tipo  de comprobante|S|
|FchProceso|String (14)|Fecha de proceso  formato  yyyymmddhhmiss|S|
|CantReg|Int (4)|Cantidad de registros del detalle del comprobante<br>o lote de comprobantes de ingreso|S|
|Resultado|String (1)|Resultado|S|
|Reproceso|String|Campo no operativo para esta versión.|N|



**FeDetResp:** El detalle del comprobante o lote de comprobantes de ingreso estará compuesta por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Concepto|Int (2)|Concepto|S|
|DocTipo|Int (2)|Código de documento identificador del comprador|S|
|DocNro|Long (11)|Nro.  De identificación del comprador|S|
|CbteDesde|Long (8)|Nro. De comprobante desde|S|
|CbteHasta|Long (8)|Nro. De comprobante registrado hasta|S|
|CbteFch|String (8)|Fecha del comprobante|N|
|Resultado|String (1)|Resultado|S|
|CAE|String (14)|Código de autorización electrónico|N|
|CAEFchVto|String (8)|Fecha de vencimiento o vencimiento de la<br>autorización|N|
|Observaciones|Array|Detalle de observaciones, del comprobante|N|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0039-00.png)


**Observaciones** : La estructura de datos Obs muestra el  detalle de observaciones para un comprobante determinado;   estará compuesta por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Code|Int (5)|Código  de observación|S|
|Msg|String (255)|Mensaje|S|



##### **Validaciones y errores** 

##### **Controles aplicados al objeto <Auth>** 

Validaciones Excluyentes 

|**Campo /**<br>**Grupo**|**Código de**<br>**error**|**Descripción de la validación**|
|---|---|---|
|||Verificación de datos registrales, Inscripción en el régimen, autorización de<br>emisión de comprobantes, domicilio fiscal.  Etc.<br>Los mensajes posibles son<br>01<br>“LA CUIT INFORMADA NO CORRESPONDE A UN RESPONSABLE<br>INSCRIPTO EN EL IMPUESTO”<br>02<br>“LA CUIT INFORMADA NO SE ENCUENTRA AUTORIZADA A EMITIR<br>COMPROBANTES ELECTRONICOS ORIGINALES O EL PERIODO DE INICIO<br>AUTORIZADO ES POSTERIOR AL DE LA GENERACION DE LA SOLICITUD”<br>03<br>“LA CUIT INFORMADA REGISTRA INCONVENIENTES CON EL<br>DOMICILIO FISCAL”<br>04<br>“LA CUIT INFORMADA NO SE ENCUENTRA AUTORIZADA A EMITIR<br>COMPROBANTES CLASE “A” O FACTURA DE CREDITO, (Esta validación no<br>aplica para comprobantes tipo C)”|
|<Cuit>|10000|05       “EL CUIT INFORMADO COMO EMISOR NO SE ENCUENTRA<br>REGISTRADO DE FORMA ACTIVA EN LAS BASES DE LA ADMINISTRACIÓN.”<br>06<br>“DEBE POSEER AL MENOS UNA ACTIVAD ACTIVA.” (Esta validación<br>no aplica para comprobantes tipo C”<br>07   “NO AUTORIZADO A EMITIR COMPROBANTES – LA CUIT INFORMADA<br>NO SE ENCUENTRA AUTORIZADA A EMITIR COMPROBANTES SEGÚN RG<br>3411” (Esta validación solo aplica para comprobante 49 – Bien Usado”)<br>08 “NO AUTORIZADO A EMITIR COMPROBANTES – LA CUIT INFORMADA<br>NO CORRESPONDE A UN EXENTO EN IVA.<br>09 “LA CUIT INFORMADA NO SE ENCUENTRA AUTORIZADA A EMITIR<br>COMPROBANTES CLASE A CON LEYENDA ‘OPERACIÓN SUJETA A<br>RETENCIÓN’”<br>10 “LA CUIT INFORMADA NO SE ENCUENTRA REGISTRADA COMO PYME<br>SEGÚN EL REGIMEN FCE”|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0040-00.png)


11 “LA CUIT INFORMADA NO TIENE ACTIVO EL DOMICILIO FISCAL ELECTRONICO” 

##### **Controles aplicados al objeto <FeCabReq>** 

##### Validaciones Excluyentes 

|**Campo /**<br>**Grupo**|**Código de**<br>**error**|**Descripción de la validación**|
|---|---|---|
|<CantReg>|10001|Cantidad de registros de detalle del comprobante o lote de comprobantes<br>de ingreso <CantReg> debe estar comprendido entre 1 y 9998.|
|<CantReg>|10002|La cantidad de registros del detalle del comprobante o lote de<br>comprobantes de ingreso debe ser igual a lo informado en cabecera del<br>comprobante o lote de comprobantes de ingreso <CantReg>|
|Cantidad de<br>registros<br>incluidos|10003|La cantidad de registros en detalle debe ser menor igual al valor permitido.<br>Consulte método FECompTotXRequest para obtener cantidad máxima de<br>registros por cada requerimiento. Para comprobantes del tipo MiPyMEs<br>(FCE), la cantidad habilitada es 1 comprobante por request|
|<PtoVta>|10004|Campo <PtoVta> debe estar comprendido  entre 1 y 99998.|
|<PtoVta>|10005|El punto de venta informado debe estar dado de alta y ser del tipo RECE.|
|<CbteTipo>|10006|Campo CbteTipo debe ser un valor numérico mayor a 0.|
|<CbteTipo>|10007|Campo CbteTipo sea:<br>- 01, 02, 03, 04, 05 ,34, 39, 60, 63, 201, 202, 203 para los clase A<br>- 06, 07, 08, 09, 10, 35, 40,64, 61, 206, 207, 208 para los clase B.<br>- 11, 12, 13, 15, 211, 212, 213 para los clase C.<br>- 51, 52, 53, 54 para los clase “A con leyenda operación sujeta a<br>retención”.<br>- 49 para los Bienes Usados.<br>Consultar método FEParamGetTiposCbte.|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0041-00.png)


##### **Controles aplicados al objeto <FeDetReq> Validaciones Excluyentes** 

|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|<CbteDesde>|10008|Campo <CbteDesde> se encuentre<br>entre 1 y 99999999.|
|<CbteHasta>|10010|Campo <CbteHasta>  se encuentre<br>entre 1 y 99999999.|
|<CbteHasta>|10011|Campo <CbteHasta>  sea mayor  o<br>igual  a <CbteDesde> para<br>comprobantes tipo B. Para<br>comprobantes tipo C <CbteHasta><br>debe ser igual a <CbteDesde>.|
|<CbteTipo> / <CbteDesde> / <CbteHasta>|10012|Para comprobantes clase “A”, “C”,<br>“A con leyenda operación sujeta a<br>retención”, “49” – Bienes Usados y<br>comprobantes MiPyMEs (FCE) el<br>campo CbteDesde debe ser igual al<br>campo CbteHasta|
|<CbteTipo> / <DocTipo>|10013|Para comprobantes clase “A” y “A<br>con leyenda operación sujeta a<br>retención” el campo  DocTipo  tenga<br>valor 80 (CUIT)|
|<CbteTipo> / <CbteDesde> / <CbteHasta>|10014|Para comprobantes clase B y<br>CbteHasta distinto a CbteDesde el<br>resultado de la operación ImpTotal /<br>(CbteHasta –CbteDesde +1) < monto<br>en pesos resultante según RG4444.|
|<CbteTipo> / <DocTipo> / <DocNro>|10015|Para comprobantes tipo B en<br>pedidos múltiples (CbteDesde<br>distinto a CbteHasta) y el resultado<br>de la operación ImpTotal /<br>(CbteHasta – CbteDesde + 1 ) <<br>monto en pesos resultante según<br>RG4444. el campo DocTipo deberá<br>ser igual a 99, el campo  DocNro<br>deberá ser cero (0).<br>Para comprobantes tipo B en<br>pedidos individuales (CbteDesde<br>igual a CbteHasta) y el resultado de<br>la operación ImpTotal / (CbteHasta –<br>CbteDesde + 1 ) < monto en pesos<br>resultante según RG4444 si el campo|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0042-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||DocTipo es igual a 99, el campo<br>DocNro deberá ser cero.<br>Para comprobantes tipo B<br>individuales (CbteDesde igual a<br>CbteHasta), si el campo DocTipo es<br>80, 86 u 87, deberá verificarse que el<br>número consignado se encuentre en<br>los padrones de ARCA. Si DocTipo es<br>80 y DocNro es 23000000000 (No<br>Categorizado) esta validación no se<br>tendrá en cuenta.<br>Si el campo DocTipo es distinto de<br>80, 86 u 87, deberá verificarse que<br>se ingrese uno de los valores<br>devueltos por el método<br>FEParamGetTiposDoc y que se<br>informe el campo DocNro.<br>Para pedidos individuales<br>(CbteDesde igual a CbteHasta) tipo B<br>con montos superiores a monto en<br>pesos resultante según RG4444 el<br>campo DocTipo  deberá ser igual a<br>algunos de los valores devueltos por<br>el  método   FEParamGetTiposDoc<br>excepto 99 y deberá informar el<br>campo DocNro.<br>Para comprobantes tipo 49 – Bienes<br>Usados, DocTipo  deberá ser igual a<br>algunos de los valores devueltos por<br>el  método   FEParamGetTiposDoc<br>excepto el 99 y deberá informar el<br>campo DocNro.<br>Para comprobantes tipo 49 – Bienes<br>Usados, si DocTipo es 80, 86 u 87,<br>deberá verificarse que el número<br>consignado se encuentra en los<br>padrones de arca.<br>Para comprobantes MiPyMEs (FCE)<br>el documento del receptor debe ser<br>80 CUIT.|
|<CbteDesde> / <CbteFch>|10016|El número de comprobante<br>informado <CbteDesde> debe ser<br>mayor en 1 al último informadopara|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0043-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||igual punto de venta y tipo de<br>comprobante. Consultar método<br>FECompUltimoAutorizado|
|||El campo <CbteFch> podrá ser:<br>-  Nulo o  comprendido  en el  rango<br>N-5 y N+5 siendo  N la fecha de<br>envío del pedido  de autorización,<br>para Concepto= 01 Productos. La<br>misma no podrá exceder el mes de<br>presentación.<br>-  Para Concepto 02, 03 el  campo<br>CbteFch puede ser nulo o<br>comprendido  en el  rango  N-10 y<br>N+10 siendo  N la fecha de envío del<br>pedido  de autorización.<br>- Deberá ser mayor o igual  al  del<br>ultimo  comprobante emitido  para<br>ese tipo y punto  de venta<br>- Para comprobantes MiPyMEs (FCE)<br>estar comprendido  en el  rango  N-5<br>y N+1 siendo N la fecha de envío del<br>pedido  de autorización. De tratarse<br>de notas de débito o crédito, la<br>fecha del comprobante puede ser<br>hasta N-5.|
|<AlicIVA>|10018|Si <ImpIVA> es igual a 0 los objetos<br><IVA> y <AlicIva> solo deben<br>informarse con ImpIVA = 3 (iva 0)<br>Si <ImpIVA> es mayor a 0 el objeto<br><IVA> y <AlicIva> son obligatorios.<br>El objeto <AlicIva> es obligatorio y<br>no debe ser nulo si ingresa <IVA><br>No aplica para comprobantes tipo C.|
|||El campo Id en AlicIVA es obligatorio<br>informarlo.|
|<AlicIVA><id>|10019|Si el tipo de comprobante es 2, 3, 7,<br>8, 52 o 53  informarlo es opcional.<br>Siempre que se informe Id, debe ser<br>un valor devueltopor el método|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0044-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||FEParamGetTiposIva.<br>No aplica para comprobantes tipo C.|
|<AlicIVA><BaseImp>|10020|El  campo  BaseImp  en AlicIVA es<br>obligatorio  y debe ser mayor a 0<br>cero. Excepto para comprobantes 2,<br>3, 7, 8, 52 o 53 que puede ser cero o<br>no ser informado.<br>No aplica para comprobantes tipo C.|
|<AlicIVA><Importe>|10021|El  campo  Importe  en AlicIVA es<br>obligatorio, mayor o igual  0 cero.<br>Excepto para comprobantes 2, 3, 7,<br>8, 52 o 53 que puede ser cero o no<br>ser informado.<br>No aplica para comprobantes tipo C.|
|<AlicIVA><id>|10022|El  campo  Id en AlicIVA no debe<br>repetirse. Deberá totalizarse por<br>alícuota.<br>No aplica para comprobantes tipo C.|
|||La suma de los campos <importe> en<br><IVA>   debe  ser igual al valor<br>ingresado  en  ImpIVA.|
|<ImpIVA> /<br><AlicIVA><importe>|10023|Margen de error:<br>Error relativo porcentual deberá ser<br><= 0.01% o el error absoluto <=0.01<br>* cantidad de alícuotas de IVA<br>ingresadas*<br>No aplica para comprobantes tipo C.|
|<Tributo>|10024|Si ImpTrib es mayor a 0 el objeto<br><Tributos> y <Tributo> son<br>obligatorios.<br>El objeto  <Tributo> es obligatorio y<br>no deber ser nulo si se incluye el<br>objeto <Tributos><br>Si impTrib es igual a cero el objeto<br><Tributos> y <Tributo> no deben<br>enviarse.|
|<Tributo><id>|10025|El  campo  <Id> en <Tributo> es<br>obligatorio  y debe ser alguno de los<br>devueltospor  el  método|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0045-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||FEParamGetTiposTributos|
|<Tributo><BaseImp>|10026|El  campo  <BaseImp>  en <Tributo><br>es obligatorio  y debe ser mayor o<br>igual a 0 cero|
|<Tributo><Alic>|10027|El  campo  <Alic>   en <Tributo> es<br>obligatorio , mayor o igual  0 cero|
|<Tributo><importe>|10028|El  campo  <Importe>  en <Tributo><br>es obligatorio , mayor o igual  0 cero|
|<ImpTrib> /<br><Tributo><importe>|10029|La suma de los importes en<br><Tributo>   debe  ser igual al valor<br>ingresado  en  <ImpTrib><br>Margen de error:<br>Error relativo porcentual deberá ser<br><= 0.01% o el error absoluto <=0.01<br>* cantidad de tributos*|
|<concepto>|10030|El campo  <Concepto>  es obligatorio<br>y debe  corresponder con algún<br>valor devuelto  por  el  método<br>FEParamGetTiposConcepto<br>1 Productos<br>2 Servicios<br>3 Productos y Servicios|
|<FchServDesde> / <FchServHasta> / <FchVtoPago>|10031|El campo “fecha desde del servicio a<br>facturar”  <FchServDesde> es<br>obligatorio si se informa “fecha<br>hasta del servicio a facturar”<br><FchServHasta> y/o “fecha de<br>vencimiento para el pago”<br><FchVtoPago>.|
|<FchServDesde> / <FchServHasta>|10032|El campo “fecha desde del servicio a<br>facturar”   <FchServDesde> no<br>puede ser posterior al campo “fecha<br>hasta del servicio a facturar”<br><FchServHasta>.|
|<FchServDesde> / <FchServHasta> / <FchVtoPago>|10033|El campo “fecha hasta del servicio a<br>facturar”   <FchServHasta> es<br>obligatorio si se informa “fecha<br>desde del servicio a facturar”<br><FchServDesde>y/o “fecha de|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0046-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||vencimiento para el pago”<br><FchVtoPago>.|
|<FchServDesde> / <FchServHasta> / <FchVtoPago>|10035|El campo “fecha de vencimiento<br>para el pago”   <FchVtoPago> es<br>obligatorio si se informa “fecha<br>desde del servicio a facturar”<br><FchServDesde> y/o “fecha hasta<br>del servicio a facturar”<br><FchServHasta>.|
|<FchVtoPago>|10036|El campo “fecha de vencimiento<br>para el pago”  <FchVtoPago>  no<br>puede ser anterior a la fecha del<br>comprobante.|
|<MonId>|10037|El campo  <MonId> es obligatorio  y<br>debe corresponder a algún valor<br>devuelto  por  el  método<br>FEParamGetTiposMonedas|
|<MonCotiz>|10038|El  campo <MonCotiz> es obligatorio<br>si no informa el campo<br>CanMisMonExt = S, y de informarse<br>debe ser mayor a 0. Si se indica que<br>el pago del comprobante se realiza<br>en la misma moneda extranjera que<br>la factura, la cotización de la<br>moneda provista debe coincidir<br>exactamente con la registrada en las<br>bases de ARCA para el día hábil<br>anterior a la fecha de emisión del<br>comprobante, si esta es anterior a la<br>fecha actual, o bien con la registrada<br>para el día hábil anterior a la fecha<br>actual, si la fecha de emisión es<br>posterior a esta. En caso contrario,<br>se puede omitir el campo de<br>Cotización de Moneda.|
|<MonId> / <MonCotiz>|10039|El  campo <MonCotiz> es obligatorio<br>, e igual a 1  cuando  se trate de<br><MonId>=PES|
|<CbtesAsoc> /<br><CbteTipo>|10040|De enviarse el tag <CbtesAsoc>,<br>entonces el campo “código de tipo<br>de comprobante”  <CbteTipo> a<br>autorizar tiene que ser 01, 02, 03,<br>06,07,08,12,13,51,52,53**, **201,|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0047-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||206 o 211<br>Para 02 y 03 pueden asociarse los<br>tipos de comprobante  01, 02, 03,<br>04, 05, 34, 39, 60, 63, 88 y 991<br>Para 07 y 08 pueden asociarse 06,<br>07, 08, 09, 10, 35, 40, 61, 64, 88 y<br>991<br>Para 12 o 13 pueden asociarse 11,<br>12, 13 y 15.<br>Para 52 o 53 pueden asociarse  51,<br>52, 53, 54, 88 y 991<br>Para 01,06 y 51 pueden asociarse 88<br>y 991<br>Para comprobantes MiPyMEs (FCE)<br>201, 206 o 211 puede asociarse los<br>comprobantes (91, 990, 991, 993,<br>994, 995).<br>Para comprobantes MiPyMEs (FCE)<br>A 202 y 203, puede asociar 201,202<br>o 203.<br>Para comprobantes MiPyMEs (FCE) B<br>207, 208 puede asociar 206, 207,<br>208.|
|||Para comprobantes MiPyMEs (FCE) C<br>212, 213 puede asociarse 211, 212,<br>213.|
|<Tirbuto><Id> / <Tirbuto><Desc>|10042|El campo  <Desc> en Tributo es<br>obligatorio cuando  se informe <Id><br>= 99.<br>Para comprobantes MiPyMEs (FCE)<br>siempre es obligatoria la descripción|
|||El campo “Importe neto no gravado”<br><ImpTotConc>. No puede ser menor<br>a cero (0).|
|<ImpTotConc>|10043|Para comprobantes tipo C debe ser<br>igual a cero (0).<br>Para comprobantes tipo 49 – Bienes<br>usados, si el emisor es<br>MONOTRIBUTISTA,este campo|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0048-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||corresponde al importe del subtotal<br>de la operación|
|<ImpOpEx>|10044|El campo “importe exento”<br><ImpOpEx>. No puede ser menor a<br>cero (0).<br>Para comprobantes tipo C debe ser<br>igual a cero (0).<br>Para comprobantes tipo 49 – Bienes<br>usados, si se encuentra inscripto en<br>MONOTRIBUTO no debe informarse<br>o debe ser igual a cero (0).|
|<ImpNeto>|10045|El campo “Importe neto  gravado”<br><ImpNeto>. No puede ser menor a<br>cero (0).<br>Para comprobantes tipo C este<br>campo corresponde al Importe del<br>Sub Total.<br>Para comprobantes tipo 49 – Bienes<br>usados, si se encuentra inscripto en<br>MONOTRIBUTO no debe informarse<br>o debe ser igual a cero (0).|
|<ImpTrib>|10046|El campo “Importe de tributos”<br><ImpTrib>. No puede ser menor a<br>cero (0).|
|<ImpIVA>|10047|El campo “Importe de IVA”<br><ImpIVA>. No puede ser menor a<br>cero (0).<br>Para comprobantes tipo C debe ser<br>igual a cero (0).<br>Para comprobantes tipo 49 – Bienes<br>usados, si se encuentra inscripto en<br>MONOTRIBUTO no debe informarse<br>o debe ser igual a cero (0).|
|<ImpTotConc> / <ImpOpEx> / <ImpNeto> / <ImpTrib> /<br><ImpIVA> / <ImpTotal>|10048|El campo  “Importe Total”<br><ImpTotal>, debe ser igual  a la<br>suma de ImpTotConc + ImpNeto +<br>ImpOpEx + ImpTrib + ImpIVA<br>Para comprobantes tipo C, el campo<br>“Importe Total” <ImpTotal>, debe<br>ser igual  a la  suma de ImpNeto +|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0049-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||ImpTrib.<br>Para comprobantes tipo 49 – Bienes<br>Usados, si se encuentra inscripto en<br>MONOTRIBUTO el campo  “Importe<br>Total” <ImpTotal>, debe ser igual  a<br>la  suma de ImpTotConc + ImpTrib.<br>Margen de error:<br>Error relativo porcentual deberá ser<br><= 0.01% o el error absoluto <=0.01|
|<FchServDesde> / <FchServHasta> / <FchVtoPago>|10049|Los campos <FchServDesde>,<br><FchServHasta>, <FchVtoPago>, es<br>obligatorio cuando el campo<br><Concepto> es igual a 2 o 3.<br>Si se informa deberá tener el<br>siguiente formato yyyymmdd.|
|<AlicIVA>|10051|Los importes informados en AlicIVA<br>se deben corresponder según el tipo<br>de iva seleccionado. Para<br>comprobantes tipo 2, 3, 7, 8, 52 y 53<br>no se tiene en cuenta esta<br>validación.<br>Margen de error:<br>Error relativo porcentual deberá ser<br><= 0.01% o el error absoluto <=0.01<br>No aplica para comprobantes tipo C|
|<Opcionales>|10052|Si envía <Opcionales>, <Opcional> es<br>obligatorio.|
|<Opcional><br><Opcional>|10053<br>10054|El campo  <Id> en <Opcionales> es<br>obligatorio  y debe ser alguno de los<br>devueltos por  el  método<br>FEParamGetTiposOpcional.<br>El campo  <Id> en <Opcionales> es<br>obligatorio  y no debe repetirse.<br>Solo pueden repetirse los<br>identificadores 1801 y 1802<br>informados para la RG 4004-E, y los<br>identificadores 2901 y 2902 para la<br>RG 4291-Seguros de Caución.|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0050-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|<Opcional>|10055|El campo  <Valor> en Opcionales es<br>obligatorio|
|Importes en general|10056|Que se informen los mismos con la<br>precisión indicada.|
|<CbteAsoc><Tipo>|10057|De enviarse el tag CbteAsoc debe<br>enviarse Tipo > a 0|
|<CbteAsoc><PtoVta>|10058|De enviarse el tag CbteAsoc debe<br>enviarse PtoVta > a 0 y < a 99999|
|<CbteAsoc><Nro>|10059|De enviarse el tag CbteAsoc debe<br>enviarse Nro > a 0 y < a 99999999|
|<CbteAsoc><Tipo> / <CbteAsoc><PtoVta> /<br><CbteAsoc><Nro>|10060|De enviarse el tag CbteAsoc, los<br>comprobantes no deben repetirse.|
|<ImpNeto> /<br><AlicIVA><BaseImp>|10061|La suma de los campos <BaseImp><br>en  <AlicIva>   debe  ser igual al valor<br>ingresado  en  ImpNeto. Esta<br>validación no deberá ser tenida en<br>cuenta, cuando el <CbteTipo> sea<br>02, 03 ,07, 08, para comprobantes<br>tipo C (11, 12, 13, 15) y para<br>Comprobantes tipo “A con leyenda<br>operación sujeta a retención” (52,<br>53)<br>Margen de error:<br>Error relativo porcentual deberá ser<br><= 0.01% o el error absoluto <=0.01<br>* cantidad de alícuotas de IVA<br>ingresadas*|
|<CbtesAsoc><CbteAsoc>|10062|Si envía <CbtesAsoc>, <CbteAsoc> es<br>obligatorio.|
|<Opcionales><Id><Valor>|10064|Si selecciona Id = 2 el valor ingresado<br>debe ser un numérico de 8 (ocho)<br>dígitos mayor o igual a 0 (cero).|
|<ImpTotal>|10065|El campo “Importe Total”<br><ImpTotal>. No puede ser menor a<br>cero (0).|
|<Opcionales><Id><Valor>|10066|Si Id = 2 y el comprobante<br>corresponde a una actividad<br>alcanzada por el beneficio de<br>Promoción Industrial en el campo|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0051-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||<Valor> se deberá informar el<br>número identificador del proyecto<br>(el mismo deberá corresponder a la<br>CUIT emisora del comprobante), si<br>no corresponde a una actividad<br>alcanzada por el beneficio el campo<br><Valor> deberá ser 0 (cero).<br>El Id = 2 solo podrá informarse<br>cuando <CbteTipo> es igual a 1, 2, 3,<br>6, 7, 8.|
|<ImpTrib> <DocTipo><DocNro>|10067|Falta informar en la sección Otros<br>Tributos el tributo con ID = 13 –<br>Percepción de IVA No Categorizado<br>según la RG 2126/2006.<br>Si <CbteTipo> es igual a 6, 7 u 8,<br><DocTipo> es 80 (CUIT), <DocNro><br>es 23000000000 (No Categorizado),<br>la suma de ImpNeto + ImpIVA es<br>mayor a 0 (cero), y el campo ImpTrib<br>= 0, debe informar el ID “13 –<br>Percepción de IVA No Categorizado“<br>en el array de tributos con un<br>importe mayor a 0 (cero)|
|<Opcionales><CbteTipo>|10068|El array <Opcionales> no es<br>obligatorio. Solo puede informarse si<br><CbteTipo> es 1, 2, 3, 4, 6, 7, 8, 9,<br>11,12, 13, 15, 49, 51, 52, 53, 54, 63,<br>64, 201, 206, 211, 203, 208, 213,<br>202, 207, 212.|
|<DocNro>|10069|El N° de documento del receptor del<br>comprobante no puede ser igual al<br>del emisor.|
|<ImpNeto>/<br><Iva>|10070|Si el importe neto es mayor a cero,<br>es obligatorio informar el array de<br>iva.|
|<Iva>|10071|Si el tipo de comprobante es C, el<br>array de IVA no debe informarse.|
|<CbteTipo>/<AlicIVA>|10075|Si el comprobante informado es tipo<br>49 – Bienes Usados, el emisor del<br>comprobante se encuentra inscripto<br>en el MONOTRIBUTO. El objeto|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0052-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||<IVA> y <AlicIva> no deben<br>informarse.|
|<Opcionales><CbteTipo>/<DocTipo>|10076|Si el comprobante informado es tipo<br>49 – Bienes Usados, es obligatorio<br>informar opcionales.<br>Ver<br>método<br>FEParamGetTiposOpcional()|
|<Opcionales><Id>/<br><Opcionales><Valor>|10077|Si informa Id = 91 el valor ingresado<br>no puede ser un blanco y debe ser<br>un alfanumérico de 100 caracteres<br>como máximo.|
|<Opcionales><Id>/<CbteTipo>|10078|Si el comprobante es del tipo 49 –<br>Bienes Usados es obligatorio<br>informar el Nombre y Apellido<br>mediante el ID = 91.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10079|Si informa Id = 92 el valor ingresado<br>debe ser un valor numérico de 3<br>posiciones.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10080|Si informa Id = 92, el contenido del<br>campo <Valor> debe corresponder a<br>un código de país valido. Ver<br>método FEParamGetTiposPaises|
|<Opcionales><Id>/<CbteTipo>|10081|Si el comprobante es del tipo 49 –<br>Bienes Usados, los valores posibles<br>para el id son  91, 92, 93.|
|<Opcionales><Id>/<br><CbteTipo>|10082|Si en el campo TipoDoc se informa<br>30, 91 o 94 se deberá informar el id<br>92 con el código del país del<br>vendedor. Consultar Método<br>FEParamGetTiposPaises.<br>Si TIPODOC es distinto de 30, 91 o 94<br>no debe informarse el id 92.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10083|Si informa Id = 93, el valor ingresado<br>no puede ser blanco y debe ser<br>alfanumérico de 250 caracteres<br>como máximo|
|<Opcionales><Id>/<CbteTipo>|10084|Si el comprobante es del tipo 49 –<br>Bienes Usados es obligatorio<br>informar el Domicilio del|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0053-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||receptor/vendedor el ID = 93.|
|<concepto>|10085|Para comprobantes tipo 49 – Bienes<br>usados, solo informar 1 – Productos|
|<Opcionales><Id>/<CbteTipo>|10086|Si el comprobante es del tipo A (1, 2,<br>3, 4, 5, 34, 39, 60, 63) e intenta<br>informar datos opcionales según<br>Resolución General 3668, los valores<br>posibles para los identificadores son<br>5, 61, 62, 7.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10088|Si informa Id = 5, el valor ingresado<br>no puede ser blanco y debe ser<br>alfanumérico de 2 caracteres.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10089|Si informa Id = 5, el contenido del<br>campo <Valor> debe corresponder a<br>un código de EXCEPCION válido<br>comprendido por alguno de los sig:<br>01 – Locador / Prestador del mismo<br>02 – Congresos / Eventos<br>03 – Operación contemplada en RG<br>74<br>04 – Bienes de Cambio<br>05 – Ropa de trabajo<br>06 – Intermediario|
|<Opcionales><Id>/<br><Opcionales><Valor>|10090|Si informa Id = 61, el valor ingresado<br>no puede ser blanco y debe ser<br>numérico de 2 caracteres.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10091|Si informa Id = 61, el contenido del<br>campo <Valor> debe corresponder a<br>un código que represente el tipo de<br>documento del firmante. Ver<br>método FEParamGetTiposDoc.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10092|Si informa Id = 62, el valor ingresado<br>no puede ser blanco y debe ser<br>numérico de 11 caracteres como<br>máximo.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10093|Se encuentra dado de baja mediante<br>redmine RM57235|
|<Opcionales><Id>/|10094|Si informa Id = 7, el valor ingresado<br>nopuede ser blancoydebe ser|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0054-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|<Opcionales><Valor>||numérico de 2 caracteres.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10095|Si informa Id = 7, el contenido del<br>campo <Valor> debe corresponder a<br>un código de carácter firmante<br>válido comprendido por alguno de<br>los sig:<br>01 – Titular<br>02 – Director / Presidente<br>03 – Apoderado<br>04 – Empleado|
|<PtoVta> / <CbteTipo>|10096|Para comprobantes tipo C, si el<br>contribuyente se encuentra<br>registrado en las bases del<br>organismo como exento, el punto de<br>venta a utilizar al momento de<br>autorizar el comprobante debe ser<br>del tipo “COMPROBANTES – EXENTO<br>EN IVA – WEB SERVICES”.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10097|Si informa id = 10 (RG 3.368<br>Establecimientos de educación<br>pública de gestión privada), el valor<br>ingresado no puede ser blanco y<br>debe ser un numerico de 1 carácter:<br>0 – Actividades no comprendidas<br>1 – Actividades comprendidas|
|<Opcionales><Id>/<br><Opcionales><Valor>|10098|Si informa id = 1011  (RG 3.368<br>Establecimientos de educación<br>pública de gestión privada), el valor<br>ingresado no puede ser blanco y<br>debe corresponder al tipo de<br>documento del titular del pago. Ver<br>método FEParamGetTiposDoc.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10099|Si informa id = 1012  (RG 3.368<br>Establecimientos de educación<br>pública de gestión privada), el valor<br>ingresado no puede ser blanco y<br>debe corresponder al n° de<br>documento del titular del pago.<br>Numérico de 11 caracteres como<br>máximo para tipo de documento 80,<br>86,87,96 o alfanumérico de 20|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0055-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||como máximo para el resto de los<br>tipos de documentos.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10110|Si informa id = 11 (RG 2.820<br>Operaciones económicas vinculadas<br>con bienes inmuebles), el valor<br>ingresado no puede ser blanco y<br>debe ser un numérico de 1 carácter:<br>0 – Actividades no comprendidas<br>1 – Actividades comprendidas|
|<Opcionales><Id>/<br><Opcionales><Valor>|10111|Si informa id = 12 (RG 3.687<br>Locación temporaria de inmuebles<br>con fines turísticos), el valor<br>ingresado no puede ser blanco y<br>debe ser un numérico de 1 carácter:<br>0 – Actividades no comprendidas<br>1 – Actividades comprendidas|
|<Opcionales><Id>|10112|Si intenta informar datos opcionales<br>según Resolución General:<br>RG 3.368 Establecimientos de<br>educación pública de gestión privada<br>(identificador 10)<br>RG 2.820 Operaciones económicas<br>vinculadas con bienes inmuebles<br>(identificador 11)<br>RG 3.687 Locación temporaria de<br>inmuebles con fines turísticos<br>(identificador 12).<br>RG 2.863 Representantes de<br>Modelos (identificador 13).<br>RG 2.863 Agencias de publicidad<br>(identificador 14).<br>RG 2.863 Personas físicas que<br>desarrollen actividad de modelaje<br>(identificador 15).<br>RG 4004-E Alquiler de inmuebles con<br>destino casa habitación<br>(identificador 17, en caso de ser<br>necesario informar titular o<br>cotitular,el identificadorque|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0056-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||acompaña al 17 es el 1801 y 1802).<br>Recordar que en un mismo<br>comprobante solo puede informar<br>identificadores opcionales para solo<br>1 resolución por comprobante.|
|||Si informa id = 10 (RG 3.368<br>Establecimientos de educación<br>pública de gestión privada) con valor<br>“1 – Actividades comprendidas”<br>Informar<br>1011 – Tipo de Documento|
|<Opcionales><Id>/<br><Opcionales><Valor>|10113|1012 – N° de documento<br>Si informa id = 10 (RG 3.368<br>Establecimientos de educación<br>pública de gestión privada) con valor<br>“0 – Actividades No comprendidas”<br>No informar<br>1011 – Tipo de Documento<br>1012 – N° de documento|
|<Opcionales><Id>/<br><Opcionales><Valor>|10114|Si informa id = 1011 o 1012 (RG<br>3.368 Establecimientos de educación<br>pública de gestión privada)  es<br>obligatorio informar el identificador<br>que representa si se encuentra<br>comprendida (id = 10, valor = 1)|
|||Si informa id = 10 (RG 3.368<br>Establecimientos de educación<br>pública de gestión privada) con valor<br>“1 – Actividades comprendidas” e<br>informa|
|<Opcionales><Id>/<br><Opcionales><Valor>|10115|ID = 1011 (Tipo de Documento) con<br>un valor que se corresponde al 80,<br>86, 87, 96 (CUIT, CUIL, CDI, DNI<br>respectivamente),  deberá<br>verificarse que el número<br>consignado en el ID = 1012 (n° de<br>documento del titular del pago), se<br>encuentra en los padrones de arca.|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0057-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|<Opcionales><Id>/<br><Opcionales><Valor>|10116|Si informa id = 13 (RG 2.863<br>Representantes de Modelos), el<br>valor ingresado no puede ser blanco<br>y debe ser un numérico de 1<br>carácter:<br>0 - Actividades no comprendidas<br>1 - Actividades comprendidas|
|<Opcionales><Id>/<br><Opcionales><Valor>|10117|Si informa id = 14 (RG 2.863<br>Agencias de publicidad), el valor<br>ingresado no puede ser blanco y<br>debe ser un numérico de 1 carácter:<br>0 - Actividades no comprendidas<br>1 - Actividades comprendidas|
|<Opcionales><Id>/<br><Opcionales><Valor>|10118|Si informa id = 15 (RG 2.863<br>Personas físicas que desarrollen<br>actividad de modelaje), el valor<br>ingresado no puede ser blanco y<br>debe ser un numérico de 1 carácter:<br>0 - Actividades no comprendidas<br>1 - Actividades comprendidas|
|<MonId>/<MonCotiz>|10119|Si la moneda es <> PES, el tipo de<br>cambio no podrá ser inferior al 2% ni<br>superior en un 400% del que<br>suministra arca como orientativo de<br>acuerdo a la cotización oficial.<br>Para poder obtener la cotización ver<br>Metodo FEParamGetCotizacion.|
|<CbteAsoc><Tipo> / <CbteAsoc><PtoVta> /<br><CbteAsoc><Nro>|10120|Si informa comprobantes asociados,<br>y sus códigos son 91, 88, 988, 990,<br>991, 993, 994, 995, 996, 997, los<br>mismos deben encontrarse<br>registrados.|
|<CbteAsoc><Tipo> / <CbteAsoc><PtoVta> /<br><CbteAsoc><Nro>|10121|Si informa comprobantes asociados,<br>y sus códigos son 91, 88, 988, 990,<br>991, 993, 994, 995, 996, 997, los<br>mismos deben encontrarse<br>confirmados.|
|<DocTipo> / <DocNro><br><CbteAsoc><Cuit>|10122|Si informa comprobantes asociados<br>y sus códigos son 91, 88, 988, 990,<br>991,993,994,995,996,997,el|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0058-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||receptor del comprobante a<br>autorizar debe ser igual al receptor<br>del comprobante asociado.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10123|Si el comprobante es del tipo B o C e<br>intenta informar datos opcionales<br>según Resolución General 4004-E,<br>los valores posibles para los<br>identificadores son 17, 1801, 1802.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10124|Si informa id = 17 (RG 4004-E<br>Locación de inmuebles destino<br>"casa-habitación"), el valor<br>ingresado no puede ser blanco y<br>debe ser un numérico de 1 carácter:<br>1 (uno) = facturación a través de<br>intermediario<br>2 (dos) = facturación directa|
|<Opcionales><Id>/<br><Opcionales><Valor>|10125|Si informa id = 1801  (RG 4004-E<br>Locación de inmuebles destino<br>"casa-habitación"), el valor<br>ingresado no puede ser blanco y<br>debe corresponder al CUIT del<br>propietario/locador. Numérico de 11<br>caracteres.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10126|Si informa Id = 1801 (RG 4004-E<br>Locación de inmuebles destino<br>"casa-habitación"), verificar que el<br>número consignado se encuentra en<br>los padrones de arca.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10127|Si informa Id = 1802 (RG 4004-E<br>Locación de inmuebles destino<br>"casa-habitación") el valor ingresado<br>no puede ser un blanco y debe ser<br>un alfanumérico de 100 caracteres<br>como máximo que representa el<br>Nombre y Apellido<br>propietario/locador.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10128|Si informa Id = 1801 (RG 4004-E<br>Locación de inmuebles destino<br>"casa-habitación") con un CUIT<br>propietario/locador no repetirlo<br>dentro de la lista de<br>propietarios/locadores.|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0059-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|<Opcionales><Id>/<br><Opcionales><Valor>|10129|Si informa id 17 con valor 1<br>(Intermediario) (RG 4004-E Locación<br>de inmuebles destino "casa-<br>habitación"), deben informarse<br>obligatoriamente los identificadores<br>1801 y 1802.<br>Si informa id 17 con valor 2 (Directo)<br>(RG 4004-E Locación de inmuebles<br>destino "casa-habitación"), pueden<br>no informarse los identificadores<br>1801, 1802. Solo informarlos cuando<br>hay otro/s propietarios/locadores.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10130|Si informa id 1801 y id 1802 (RG<br>4004-E Locación de inmuebles<br>destino "casa-habitación"), la<br>cantidad de opcionales con id 1801 y<br>1802 deben ser iguales.|
|<Opcionales><Id>/<br><Opcionales><Valor><br><Auth><Cuit>|10131|Si informa Id = 1801 (RG 4004-E<br>Locación de inmuebles destino<br>"casa-habitación") con un CUIT<br>propietario/locador no puede ser el<br>mismo que el emisor del<br>comprobante.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10132|Si informa id 1801 y id 1802 (RG<br>4004-E Locación de inmuebles<br>destino "casa-habitación"), es<br>obligatorio informar el id 17 con<br>valor 1 (Intermediario) o 2 (Directo).|
|<Compradores>/<Comprador>|10133|Si envía compradores, comprador es<br>obligatorio y no debe ser vacío.|
|<FeCabReq><CbteTipo>/<br><Compradores>|10134|La estructura compradores se<br>encuentra habilitada para<br>comprobantes tipo A, B, C o M.|
|<Compradores>/<Comprador>/<DocTipo>|10135|Si envía compradores, el tipo de<br>documento del comprador es<br>obligatorio informarlo.|
|<FECAEDetRequest><DocTipo>/<br><Compradores>|10136|Solo informar compradores cuando<br>el tipo de documento del receptor<br>del comprobante es 80, 86, 87<br>(CUIT, CUIL, CDI respectivamente).|
|<Compradores>/<Comprador>/<DocTipo>|10137|Los tipos de documentos habilitados<br>a informar sobre el comprador son|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0060-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||80, 86, 87  (CUIT, CUIL, CDI<br>respectivamente).|
|<Compradores>/<Comprador>/<DocNro>|10138|Si envía compradores, el número de<br>documento del comprador es<br>obligatorio informarlo.|
|<Compradores>/<Comprador>/<DocNro>|10139|Si envía compradores, el número de<br>documento debe ser un documento<br>con formato válido, numérico de 11<br>caracteres.|
|<Auth>/<Cuit><br><Compradores>/<Comprador>/<DocNro>|10140|Si envía compradores, el número de<br>documento del comprador no puede<br>ser igual al número de documento<br>del emisor del comprobante|
|<Compradores>/<Comprador>|10141|Si envía compradores, los mismos no<br>pueden repetirse en la lista.|
|<Compradores>/<Comprador>/<Porcentaje>|10142|Si envía compradores, el porcentaje<br>de titularidad del comprador es<br>obligatorio informarlo.|
|<Compradores>/<Comprador>/<Porcentaje>|10143|Si envía compradores, el porcentaje<br>de titularidad debe ser un valor<br>numérico de 2 enteros y 2<br>decimales, los cuales deben ser<br>valores mayores a cero.|
|<Compradores>/<Comprador>/<Porcentaje>|10144|Si envía compradores, el porcentaje<br>de titularidad debe ser mayor a cero.|
|<Compradores>/<Comprador>|10145|Si envía compradores, los<br>compradores informados deben ser<br>al menos 2. Uno de los dos debe ser<br>el receptor del comprobante.|
|<FECAEDetRequest><DocTipo><br><FECAEDetRequest><DocNro><br><Compradores>/<Comprador>/<DocTipo>|10146|Si envía compradores, el comprador<br>de mayor porcentaje de titularidad<br>debe coincidir con el receptor del<br>comprobante.|
|<Compradores>/<Comprador>/<DocNro>|||
|<Compradores>/<Comprador>/<Porcentaje>|10147|Si envía compradores, la sumatoria<br>de todos los porcentajes de<br>titularidad debe ser del 100%.|
|<Compradores>/<Comprador>/<DocNro>|10148|Si envía compradores, los<br>compradores deben encontrarse<br>registrados en elpadrón de arca,en|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0061-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||condición activa.|
|<Compradores>/<Comprador>/<DocNro>|10149|Si envía compradores, y el tipo de<br>comprobante es “A” o “A con<br>leyenda operación sujeta a<br>retención”, el receptor o al menos<br>uno de los compradores deben<br>encontrarse registrados de forma<br>activa en el Impuesto al Valor<br>Agregado o Responsable<br>Monotributo.|
|<FECAEDetRequest><Concepto>/<br><Compradores>|10150|Solo enviar compradores cuando el<br>concepto es 1 – PRODUCTO|
|<CbteAsoc><Cuit>|10151|Si informa Cuit en comprobantes<br>asociados, no informar en blanco, el<br>mismo debe ser un valor de 11<br>caracteres numéricos.<br>Para comprobante del tipo MiPyMEs<br>(FCE) del tipo débito o crédito es<br>obligatorio informar el campo.|
|<CbteFch>/<Concepto>|10152|Si informa fecha de comprobante<br><CbteFch> para el Concepto del tipo<br>“01 – Productos” con fecha superior<br>a la fecha de envío de autorización,<br>el mes de la fecha del comprobante<br><CbteFch> debe coincidir con el mes<br>de la fecha de envío de autorización.<br>Si informa fecha de comprobante<br><CbteFch> para comprobantes del<br>tipo MiPyMEs (FCE) con fecha<br>superior a la fecha de envío de<br>autorización, el mes de la fecha del<br>comprobante <CbteFch> debe<br>coincidir con el mes  de la fecha de<br>envío de autorización.|
|<FeCabReq><CbteTipo>/<br><FECAEDetRequest><CbtesAsoc>|10153|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE) y<br>corresponde a un comprobante de<br>débito o crédito, es obligatorio<br>informar comprobantes asociados.|
|<FeCabReq><CbteTipo>/|10154|Si el tipo de comprobante que está<br>autorizando es MiPyMEs(FCE) y|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0062-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|<CbteAsoc><Tipo><PtoVta><Nro><Cuit>||corresponde a un comprobante de<br>débito o crédito. Tener en cuenta<br>que:<br>- sí el comprobante asociado  se<br>encuentra rechazado por el<br>comprador hay que informar el<br>código de anulación<br>correspondiente sobre el campo<br>"Adicionales por RG",  códigos 22  -<br>Anulación. Valor “S”<br>- sí el comprobante asociado  no se<br>encuentra rechazado por el<br>comprador hay que informar el<br>código de no anulación<br>correspondiente sobre el campo<br>"Adicionales por RG",  códigos 22  -<br>Anulación. Valor “N”|
|<Auth><Cuit><br><FeCabReq><CbteTipo>/<br><CbteAsoc><Cuit>|10155|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), el<br>CUIT del emisor del comprobante<br>asociado debe coincidir con el CUIT<br>del emisor del comprobante a<br>autorizar.|
|<FeCabReq><CbteTipo>/<br><CbteAsoc><Tipo>|10156|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE),<br>Débito o Crédito sin código de<br>Anulación siempre debe asociar 1<br>comprobante tipo factura|
|<FeCabReq><CbteTipo>/<br><CbteAsoc><Tipo>|10157|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE),<br>Débito o Crédito sin código de<br>Anulación solo puede asociar:<br>Para comprobantes A, asociar 201 o<br>(91, 88, 988, 990, 991, 993, 994, 995,<br>996, 997).<br>Para comprobantes B, asociar 206 o<br>(91, 88, 988, 990, 991, 993, 994, 995,<br>996, 997).<br>Para comprobantes C, asociar 211 o<br>(91, 88, 988, 990, 991, 993, 994, 995,<br>996, 997).|
|<FeCabReq><CbteTipo>/|10158|Si el tipo de comprobante que está|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0063-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|<CbteAsoc> / <Tipo> / <PtoVta> /<br><Nro> / <Cuit> / <CbteFch>||autorizando es MiPyMEs (FCE),<br>Débito o Crédito, es obligatorio<br>informar la fecha del comprobante<br>asociado|
|<FeCabReq><CbteTipo>/<br><FeDetReq>/<CbteFch>/<br><CbteAsoc> / <Tipo> / <PtoVta> /<br><Nro> / <Cuit> / <CbteFch>|10159|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE),<br>Débito o Crédito, la fecha del<br>comprobante asociado tiene que ser<br>igual o menor a la fecha del<br>comprobante que se está<br>autorizando|
|<FeCabReq><CbteTipo>/<br><CbteAsoc> / <Tipo> / <PtoVta> /<br><Nro> / <Cuit> / <CbteFch>|10160|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE),<br>Débito o Crédito, el comprobante<br>debe existir autorizado en las bases<br>de esta Administración con la misma<br>fecha informada en el asociado.|
|<FeCabReq><CbteTipo>/<br><FECAEDetRequest><DocTipo><DocNro>|10161|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), el<br>receptor del comprobante debe<br>tener habilitado el domicilio fiscal<br>electrónico|
|<FeCabReq><CbteTipo>/<br><Opcionales>|10162|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE)<br>es obligatorio informar <Opcionales>|
|<FeCabReq><CbteTipo>/<br><FchVtoPago>|10163|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), Tipo<br>201 - FACTURA DE CREDITO ELEC-<br>TRONICA MiPyMEs (FCE) A / 206 -<br>FACTURA DE CREDITO ELECTRONICA<br>MiPyMEs (FCE) B / 211 - FACTURA<br>DE CREDITO ELECTRONICA MiPyMEs<br>(FCE) C,  es obligatorio informar Fch-<br>VtoPago<br>i|
|<FeCabReq><CbteTipo>/<br><FchVtoPago> / <FECAEDetRequest><CbteFch>|10164|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), la fe-<br>cha de vencimiento de pago  <FchV-<br>toPago> debe ser posterior o igual a<br>la fecha de emisión <CbteFch> o fe-<br>cha de presentación (fecha actual),<br>laque seaposterior|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|10165|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), in-<br>forma opcionales,el valor correcto|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0064-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||para el código 2101 es un CBU nu-<br>mérico de 22 caracteres.<br>i|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|10166|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), in-<br>forma opcionales, el valor correcto<br>para el código 2102 es un ALIAS alfa-<br>numérico de 6 a 20 caracteres.|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|10167|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), in-<br>forma opcionales, el valor correcto<br>para el código 22 es “S” o “N”:<br>S = Es de Anulación<br>N = No es de Anulación|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|10168|Si el tipo de comprobante que está<br>autorizando es Factura (201, 206,<br>211) del tipo MiPyMEs (FCE), infor-<br>ma opcionales, es obligatorio infor-<br>mar CBU.<br>i|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|10169|Si el tipo de comprobante que está<br>autorizando NO es MiPyMEs (FCE),<br>no informar los códigos 2101, 2102,<br>22,27|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|10170|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), es<br>obligatorio informar al menos uno<br>de los sig. códigos 2101,22,27.<br>i|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|10171|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), Fac-<br>tura (201, 206, 211), no informar Có-<br>digo de Anulación|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|10172|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), Debi-<br>to (202, 207, 212) o Crédito (203,<br>208, 213) No informar CBU,  ALIAS y<br>Transferencia.|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|10173|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), Debi-<br>to (202, 207, 212) o Crédito (203,<br>208, 213) informar Código de Anula-<br>ción|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|10174|Si el tipo de comprobante que está<br>autorizando es factura MiPyMEs<br>(FCE), el CBU debe estar registrado<br>en las bases de esta administración,<br>vigente y pertenecer al emisor del<br>comprobante.|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0065-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|<FeCabReq><CbteTipo>/<br><FchVtoPago>|10175|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), el<br>campo “fecha de vencimiento para<br>el pago”  <FchVtoPago>  no debe<br>informarse si NO es Factura de<br>Crédito. En el caso de ser Débito o<br>Crédito, solo puede informarse si es<br>de Anulación.|
|<FeCabReq><CbteTipo>/<br><CbteTipo> / <DocNro>|10176|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), el<br>campo DocNro para comprobantes<br>deberá ser un valor registrado en el<br>padrón de arca, en condición activa.|
|<FeCabReq><CbteTipo>/<br><CbteTipo> / <DocNro>|10177|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE) del<br>tipo A, el receptor del comprobante<br>informado en DocTipo y  DocNro<br>debe corresponder a un<br>contribuyente activo en el Impuesto<br>al Valor Agregado.<br>Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE) del<br>tipo B, el receptor del comprobante<br>informado en DocTipo y  DocNro<br>debe corresponder a un<br>contribuyente activo en el Impuesto<br>Iva, Monotributo o Exento.<br>Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE) del<br>tipo C, el receptor del comprobante<br>informado en DocTipo y  DocNro<br>debe corresponder a un<br>contribuyente activo en el Impuesto<br>Iva, Monotributo o Exento.|
|<FeCabReq><CbteTipo>/<br><CbteTipo> / <DocNro>|10178|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE) no se<br>permite informar DocNro<br>23000000000 (No Categorizado)|
|<FeCabReq><CbteTipo>/<br><CbteTipo> / <DocNro>|10180|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), el<br>receptor del comprobante<br>informado en DocTipo y  DocNro<br>debe corresponder a un<br>contribuyente caracterizado como|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0066-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||GRANDE o que opto por PYME. Su<br>activida principal debe<br>corresponderse con alguna de las<br>alcanzadas por el régimen.|
|<FeCabReq><CbteTipo>/<MonId><br><CbteAsoc>|10181|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), débi-<br>to o crédito, el mismo debe tener la<br>misma moneda que el comprobante<br>asociado o Pesos para ajuste en las<br>diferencias de cambio (post acepta-<br>ción/rechazo)|
|<FeCabReq><CbteTipo>/<br><FECAEDetRequest><DocTipo><DocNro>/<br><CbteAsoc>|10183|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), es<br>débito o crédito, deben coincidir<br>emisores y receptores.<br>Si el comprobante ES de anulación,<br>para autorizar un débito, el tipo de<br>comprobante a asociar debe ser<br>crédito y para autorizar un crédito,<br>el tipo de comprobante a asociar<br>debe ser una factura o un débito.|
|<FeCabReq><CbteTipo>/<MonId><br><CbteAsoc>/<br><FeCabReq><ImpTotal>|10184|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), es<br>crédito el monto del comprobante a<br>autorizar no puede ser mayor o igual<br>al saldo actual de la cuenta<br>corriente. Ver micrositio factura de<br>crédito|
|<FeCabReq><CbteTipo>/<br><CbteAsoc>/|10186|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), es<br>crédito o débito A, de anulación,<br>solo se encuentra habilitado asociar<br>un comprobante de crédito A.<br>Utilizar debito para anular crédito o<br>utilizar crédito para anular débito o<br>factura.|
|<FeCabReq><CbteTipo>/<br><CbteAsoc>/|10187|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), es<br>crédito o débito B, de anulación,<br>solo se encuentra habilitado asociar<br>un comprobante de crédito B.<br>Utilizar debito para anular crédito o<br>utilizar créditopara anular débito o|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0067-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||factura.|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|10189|Puede identificar una o varias<br>Referencias Comerciales según<br>corresponda. Informar bajo el<br>código 23. Campo alfanumérico de<br>50 caracteres como máximo.|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|10190|Si informa opcionales con más de un<br>identificador 23 – Referencia<br>Comercial, no repetir el valor.|
|<Auth><Cuit>/<br><FeCabReq><CbteTipo>/<br><FECAEDetRequest><DocNro>/<br><FECAEDetRequest><ImpTotal> /<br><FECAEDetRequest><MonCotiz> / Tope|10192|Según la categorización de las CUITs<br>emisora y receptora y el monto<br>facturado debe realizar una factura<br>de crédito electrónica MiPyMEs<br>(FCE). Ver micrositio.|
|<FeCabReq><CbteTipo>/<br><CbteAsoc>/|10193|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), es<br>crédito o débito C, de anulación,<br>solo se encuentra habilitado asociar<br>un comprobante de crédito C.<br>Utilizar debito para anular crédito o<br>utilizar crédito para anular débito o<br>factura.|
|<FeCabReq><CbteTipo>/<br><Compradores>|10194|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), no se<br>encuentra habilitado informar<br>compradores.|
|<DocTipo>/<br><DocNro>/|10195|Si el tipo de documento del receptor<br>del comprobante que está<br>autorizando es CUIT (código Tipo de<br>Documento 80) y la CUIT se<br>encuentra inactiva por haber sido<br>incluida en la consulta de facturas<br>apócrifas.|
|<FeCabReq><CbteTipo>/<br><FECAEDetRequest><PeriodoAsoc>|10196|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE), no se<br>encuentra habilitado informar<br>PeriodoAsoc.|
|<FeCabReq><CbteTipo>/<br><FECAEDetRequest><CbtesAsoc>/<br><FECAEDetRequest><PeriodoAsoc>|10197|Si el comprobante es Debito o<br>Credito, se deberá informar de<br>forma obligatoria los campos Fecha<br>Comprobantes Asociados|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0068-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||Desde/Hasta, o al menos un<br>comprobante asociado.|
|<FeCabReq><CbteTipo>/<br><FECAEDetRequest><PeriodoAsoc>|10198|Si el comprobante es Factura no se<br>deberá informar los campos Fecha<br>Comprobantes Asociados<br>Desde/Hasta|
|<FECAEDetRequest><PeriodoAsoc><FchDesde>|10199|Si envía estructura <PeriodoAsoc> es<br>obligatorio enviar <FchDesde>.|
|<FECAEDetRequest><PeriodoAsoc><FchHasta>|10203|Si envía estructura <PeriodoAsoc> es<br>obligatorio enviar <FchHasta>.|
|<FECAEDetRequest><PeriodoAsoc><FchDesde>|10204|El campo <PeriodoAsoc><br><FchDesde> debe corresponder a<br>una fecha valida con formato<br>YYYYMMDD|
|<FECAEDetRequest><PeriodoAsoc><FchHasta>|10205|El campo PeriodoAsoc.FchHasta<br>debe corresponder a una fecha<br>valida con formato YYYYMMDD|
|<FECAEDetRequest><PeriodoAsoc><FchDesde>/<br><FECAEDetRequest><PeriodoAsoc><FchHasta>|10206|Las fechas informadas en<br><PeriodoAsoc> deben ser superiores<br>a 01/01/2006|
|<FECAEDetRequest><PeriodoAsoc><FchDesde>/<br><FECAEDetRequest><PeriodoAsoc><FchHasta>|10207|Las fechas informadas en<br><PeriodoAsoc>,<FchHasta> debe ser<br>superior o igual a <FchDesde>.|
|<FECAEDetRequest><PeriodoAsoc><FchHasta>|10208|Las fecha informada en<br><PeriodoAsoc>.<FchHasta> debe ser<br>anterior o igual a la fecha de emisión<br>del comprobante que estamos<br>autorizando|
|<FECAEDetRequest><CbteFch>/<br><FECAEDetRequest><CbtesAsoc><CbteFch>|10210|Si el comprobante asociado se<br>autorizó de forma electrónica y tiene<br>una fecha de emisión posterior a la<br>fecha de emisión del comprobante<br>por el cual se está solicitando la<br>autorización, ambos deberán ser del<br>mismo mes/año.|
|<FECAEDetRequest><CbtesAsoc><CbteFch>|10211|Informar de forma obligatoria la<br>fecha de Emisión del comprobante<br>asociado si el punto de venta del<br>comprobante asociado es<br>Controlador Fiscal o FactuWeb y el<br>tipo de Comprobante asociado es<br>Factura,Recibo,Nota de|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0069-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||Débito/Nota de Crédito|
|<FECAEDetRequest><CbtesAsoc><CbteFch>|10212|De informar fecha de Emisión del<br>comprobante asociado y el punto de<br>venta del comprobante asociado es<br>Controlador Fiscal o FactuWeb, la<br>fecha no puede ser posterior al día<br>de hoy.|
|<FECAEDetRequest><CbtesAsoc><CbteFch>|10213|Si se informan deben tener el<br>siguiente formato yyyymmdd.|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|10214|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE),<br>informa opcionales, el tipo de dato<br>correcto para el código 27 es un<br>alfanumérico de 3 caracteres.|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|10215|Si el tipo de comprobante que está<br>autorizando es MiPyMEs (FCE),<br>informa opcionales y el código es 27,<br>los valores posibles son:<br>SCA = "TRANSFERENCIA AL SISTEMA<br>DE CIRCULACION ABIERTA"<br>ADC = "AGENTE DE DEPOSITO<br>COLECTIVO"|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|10216|Si el tipo de comprobante que está<br>autorizando es Factura del tipo<br>MiPyMEs (201, 206, 211),  es<br>obligatorio informar <Opcionales><br>con id = 27. Los valores posibles son<br>SCA o ADC.|
|<FECAEDetRequest><Actividades><Actividad>|10218|Si envía estructura de Actividades,<br>Actividad es obligatorio enviarlo.|
|<FECAEDetRequest><Actividades><Actividad><Id>|10219|Si envía estructura de Actividades,<br>Actividad es obligatorio enviarlo y no<br>debe estar vacío.|
|<FECAEDetRequest><Actividades><Actividad><Id>|10220|El identificador de actividad<br>informado tiene que ser una de las<br>actividades habilitadas. Consultar<br>método FEParamGetActividades.|
|<FECAEDetRequest><Actividades><Actividad><Id>|10221|De enviarse el tag Actividades, las<br>actividades no deben repetirse.|
|<FECAEDetRequest><Actividades><Actividad><Id>|10222|De enviarse actividades, las mismas<br>no deben corresponder a distintos|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0070-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||grupos según RG. Es decir, si informa<br>actividades Cárnicas, no pueden<br>estar combinadas con actividades<br>Harineras, de Tabaco, etc.|
|<FECAEDetRequest><Actividades><Actividad><Id>|10223|De enviarse actividades, las mismas<br>deben encontrarse activas para el<br>emisor del comprobante. Ver<br>método FEParamGetActividades.|
|<FECAEDetRequest><Actividades><Actividad><Id> /<br><Concepto>|10224|De enviarse actividades<br>pertenecientes al grupo de<br>actividades Cárnicas, las mismas<br>deben enviarse con comprobantes<br>con Concepto del tipo Producto o<br>Productos y Servicios.|
|<FECAEDetRequest><Actividades><Actividad><Id><br>/<CbtesAsoc><CbteAsoc><Tipo>|10225|Si las actividades informadas<br>corresponden a actividades Cárnicas,<br>informar remito asociado 995 -<br>Remito Electrónico Cárnico.|
|<FECAEDetRequest><Actividades><Actividad><Id><br>/<CbtesAsoc><CbteAsoc><Tipo>|10226|Si las actividades informadas<br>corresponden a actividades Harinas,<br>informar remito asociado 993 -<br>Remito Electrónico Harinero -<br>Automotor o<br>994 - Remito Electrónico Harinero -<br>Ferroviario.|
|<FECAEDetRequest><Actividades><Actividad><Id><br>/<CbtesAsoc><CbteAsoc><Tipo>|10227|Si las actividades informadas<br>corresponden a actividades Tabaco<br>en Hebras, informar remito asociado<br>88 - Remito Electrónico de Tabaco<br>Acondicionado.|
|<FECAEDetRequest><Actividades><Actividad><Id><br>/<CbtesAsoc><CbteAsoc><Tipo>|10228|Si informa remito 995 - Remito<br>Electrónico Cárnico, es obligatorio<br>informar una actividad Cárnica.|
|<FECAEDetRequest><Actividades><Actividad><Id><br>/<CbtesAsoc><CbteAsoc><Tipo>|10229|Si informa remito 993 - Remito<br>Electrónico Harinero - Automotor o<br>994 - Remito Electrónico Harinero –<br>Ferroviario, es obligatorio informar<br>una actividad Harinera.|
|<FECAEDetRequest><Actividades><Actividad><Id><br>/<CbtesAsoc><CbteAsoc><Tipo>|10230|Si informa remito 88 - Remito<br>Electrónico de Tabaco<br>Acondicionado., es obligatorio<br>informar una actividad|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0071-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||correspondiente a Tabaco<br>Acondicionado.|
|<FECAEDetRequest><Actividades><Actividad><Id><br>/<CbtesAsoc><CbteAsoc|10231|Si informa actividades indicadas en<br>la RG, es obligatorio informar<br>comprobantes asociados.|
|<CbteAsoc><Tipo> / <CbteAsoc><PtoVta> /<br><CbteAsoc><Nro>|10232|Si informa comprobantes asociados,<br>y sus códigos corresponden a 91, 88,<br>988, 990, 991, 993, 994, 995, 996,<br>997, los mismos no deben<br>encontrarse asociado a otro<br>comprobante.|
|<FECAEDetRequest> / <CanMisMonExt>|10239|Si informa el campo CanMisMonExt,<br>los valores posibles son S o N y no<br>debe quedar vacio.|
|<FECAEDetRequest> / <CanMisMonExt>|10240|Si informa el campo MonCotiz, el<br>mismo no podra superar en 1 a la<br>cotizacion oficial. Ver Metodo<br>FEParamGetCotizacion.|
|<FECAEDetRequest> / <CanMisMonExt>|10241|Si informa MonId = PES, el campo<br>CanMisMonExt no debe informarse<br>o informarse con el valor N.|
|<FECAEDetRequest> / <CondicionIVAReceptorId>|10242|El campo de identificación de la<br>Condición de IVA del receptor no es<br>un valor permitido. Para mayor<br>detalle consular el método<br>FEParamGetCondicionIvaReceptor.|
|<FECAEDetRequest> / <CondicionIVAReceptorId>|10243|El campo de identificación de<br>Condición de IVA del receptor no es<br>valido para la clase de comprobante<br>informado. Para mas detalle<br>consultar el Método:<br>FEParamGetCondicionIvaReceptor|
|<FECAEDetRequest> / <CondicionIVAReceptorId>|10246|Campo Condición Frente al IVA del<br>receptor es obligatorio conforme a<br>lo reglamentado por la Resolución<br>General N° 5616. Para mas<br>información consular método<br>FEParamGetCondicionIvaReceptor.|
|<FECAEDetRequest> / <DocNro>|10247|La CUIT receptora informada está<br>inactiva o es inválida. Esta validación<br>es excluyente salvo si el tipo de<br>comprobante informado es Nota de|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0072-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||Crédito.|
|<FECAEDetRequest> / <DocNro>|10248|La CUIT receptora se encuentra<br>limitada por haber sido<br>caracterizada como sujeto no<br>confiable en materia de Seguridad<br>Social. Esta validación es excluyente<br>salvo si el tipo de comprobante<br>informado es Nota de Crédito.|
|<Cuit> / <FeCabReq><CbteTipo>|10251|Por las Condiciones de la CUIT<br>Emisora, No corresponde realizar el<br>Comprobante. Las entidades<br>financieras no pueden emitir<br>comprobantes del tipo MiPyMEs<br>(FCE).|
|<CbteTipo> / <DocTipo> / <DocNro>|10270|Por las condiciones de la CUIT<br>emisora, no corresponde la<br>utilización del tipo de documento<br>( DocTipo) = 31. El mismo solo esta<br>destinado a entidades financieras.|
|<CbteTipo> / <DocTipo> / <DocNro>|10271|El campo  DocNro es invalido. Si<br>informa DocTipo = 31, el numero de<br>documento debe ser numérico hasta<br>4 dígitos|
|<CbteTipo> / <DocTipo> / <CondicionIVAReceptorId>|10272|Campo Condición IVA receptor no<br>permitido. Para entidades<br>financieras, si selecciona<br>TipoDoc=31, el campo Condición<br>Frente al IVA del Receptor debe<br>completarse con el valor = 15 (IVA<br>No Alcanzado)|
|<Opcionales><Id>|10273|Opcionales. Id 2901 , solo se<br>encuentran disponibles para los<br>comprobantes que tipo 'A' (1, 2, 3) o<br>'B' (6, 7, 8), siempre y cuando el<br>emisor corresponda a contribuyente<br>de Seguros de Caución y use un<br>Punto de Venta SEGWS.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10274|Opcionales. Id 2901 - La póliza<br>ingresada en el campo VALOR no es<br>valido. Se espera un alfanumérico de<br>30 caracteres como máximo (el valor<br>no puede ser vacío)|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0073-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|<Opcionales><Id>|10275|Opcionales. Id 2902 , solo se<br>encuentran disponibles para los<br>comprobantes que tipo 'A' (1, 2, 3) o<br>'B' (6, 7, 8), siempre y cuando el<br>emisor corresponda a contribuyente<br>de Seguros de Caución y use un<br>Punto de Venta SEGWS|
|<Opcionales><Id>/<br><Opcionales><Valor>|10276|Opcionales. Id 2902 - El endoso<br>ingresado en el campo VALOR no es<br>valido. Se espera un alfanumérico de<br>30 caracteres como máximo (el valor<br>no puede ser vacío)|
|<Opcionales><Id>/<br><Opcionales><Valor>|10277|Si esta empadronado como emisor<br>de Seguros de Caución, y utiliza<br>puntos de venta SEGWS, deben<br>informarse obligatoriamente los<br>identificadores 2901 y 2902.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10278|Para emisores de Seguros de<br>Caución, si utiliza punto de venta del<br>tipo SEGWS, deben informarse<br>obligatoriamente los identificadores<br>2901 y 2902.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10279|Los identificadores 2901 / 2902 solo<br>deben informarse si el emisor<br>corresponde a Seguros de Caución,<br>si utiliza punto de venta del tipo<br>SEGWS.|
|<Opcionales><Id>/<br><Opcionales><Valor>|10280|De informar los identificadores 2901<br>y 2902, no se deben informar mas<br>de 6000 opcionales (no informar<br>mas de 3000 combinaciones de<br>póliza/endoso).|
|<Opcionales><Id>/<br><Opcionales><Valor>|10281|Opcionales Póliza/Endoso - La<br>cantidad de identificadores 2901<br>deben ser iguales a la cantidad de<br>identificadores 2902.|
|<Cuit> / <PtoVta>|10282|Si utiliza punto de venta del tipo<br>SEGWS, la CUIT emisora debe<br>pertenecer a la nomina de Seguros<br>de Caucion.|
|<CbteTipo> / <DocTipo> / <DocNro>|10284|El número de documento receptor<br>informado no corresponde al Tipo|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0074-00.png)


|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||de Documento receptor indicado<br>(CUIT).|



##### **Validaciones No Excluyentes** 

|Campo / Grupo|Código<br>de<br>Observ.|**Descripción de la validación**|
|---|---|---|
|<CbteTipo> / <DocNro>|10017|El campo DocNro para comprobantes<br>Tipo “A” y “A con leyenda operación<br>sujeta a retención” deberá ser un<br>valor registrado en el padrón de<br>ARCA, en condición activa.|
|<CbteAsoc><Tipo> / <CbteAsoc><PtoVta> /<br><CbteAsoc><Nro>|10041|Si el punto de venta del comprobante<br>asociado (campo <PtoVta> de<br><CbtesAsoc>) es electrónico, el<br>número de comprobante debe obrar<br>en las bases del organismo para el<br>punto de venta y tipo de<br>comprobante informado.|
|DocTipo / DocNro|10063|Para comprobantes Clase “A” y “A con<br>leyenda operación sujeta a retención”<br>el receptor del comprobante<br>informado en <DocTipo> y  <DocNro><br>debe corresponder a un<br>contribuyente activo en el Impuesto<br>al Valor Agregado o Responsable<br>Monotributo.|
|<Auth><Cuit>/<br><DocTipo>/<br><DocNro>/|10188|Si el tipo de comprobante que está<br>autorizando es 1 - Factura A o 4 -<br>Recibo A o 6 - Factura B o 9 - Recibo B<br>o 11 - Factura C o 15 - Recibo C, por la<br>categorización de las cuits emisora y<br>receptora,  se deberia realizar una<br>factura de crédito electrónica.|
|<FECAEDetRequest><Tributos><Id>/<br><FECAEDetRequest><PeriodoAsoc><FchDesde>/<br><FECAEDetRequest><PeriodoAsoc><FchHasta>|10209|Si en la estructura Tributos informa<br>percepciones,<br><PeriodoAsoc>.<FchDesde> y<br><PeriodoAsoc>.<FchHasta> deben<br>corresponder al mismo Mes/Anio|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0075-00.png)


|Campo / Grupo|Código<br>de<br>Observ.|**Descripción de la validación**|
|---|---|---|
|<CbteTipo> / <DocNro>|10217|Para comprobantes Clase “A” y “A con<br>leyenda operación sujeta a<br>retención”, donde el receptor del<br>comprobante informado en<br><DocTipo> y  <DocNro> se encuentra<br>activo en el Impuesto Responsable<br>Monotributo, “El crédito fiscal<br>discriminado en el presente<br>comprobante solo podrá ser<br>computado a efectos del<br>Procedimiento permanente de<br>transición al Régimen General.”|
|<CbteTipo> / <DocNro>|10234|Para comprobantes Clase “A” y “A con<br>leyenda operación sujeta a<br>retención”, se ha detectado que esta<br>pendiente de presentación el<br>formulario de habilitación de<br>comprobantes o su fecha de<br>presentación es anterior a la fecha de<br>alta en IVA. Para el caso que el<br>comprobante no sea una Nota de<br>Crédito, se debe proceder a anular la<br>operación clase “A” o “A con leyenda<br>operación sujeta a retención” emitida,<br>mediante una Nota de Crédito.|
|<CbteTipo> / <DocNro> / <FECAEDetRequest> /<br>ImpTotal|10235|El monto total del comprobante<br>emitido, excede el límite establecido<br>para la categoría máxima de<br>Monotributo. Por tal motivo,<br>quedarías excluido automáticamente<br>teniendo que solicitar el alta de los<br>tributos (impositivos y de los recursos<br>de la seguridad social) en el régimen<br>general de acuerdo con tu actividad.|
|<CbteTipo> / <DocNro> / <FECAEDetRequest> /<br>ImpTotal|10236|El monto del comprobante emitido,<br>excede el límite establecido para su<br>categoría de Monotributo. Tenelo en<br>cuenta para la próxima<br>recategorización.|
|<FECAEDetRequest> / ImpTotal / <CbteAsoc>|10237|El importe de la nota de crédito<br>supera el monto del comprobante<br>asociado que estás ajustando. Verificá<br>los montos ingresados y de tratarse<br>de un error,tenésque efectuar el|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0076-00.png)


|Campo / Grupo|Código<br>de<br>Observ.|**Descripción de la validación**|
|---|---|---|
|||ajuste o anulación de la operación<br>según corresponda.|
|<FECAEDetRequest> / <DocNro>|10238|La CUIT receptora ingresada no existe.|
|<FECAEDetRequest> / <CondicionIVAReceptorId>|10245|El campo Condición Frente al IVA del<br>receptor resultará obligatorio<br>conforme lo reglamentado por la<br>Resolución General N° 5616. Para mas<br>información consular método<br>FEParamGetCondicionIvaReceptor.|
|<FECAEDetRequest> / <DocNro>|10249|El número de documento informado<br>para el sujeto receptor corresponde a<br>un sujeto fallecido, sin sucesión<br>indivisa registrada.|
|<DocTipo> / <DocNro> / <Tributo>|10283|Falta informar en la sección Otros<br>Tributos el tributo con ID = 13 –<br>Percepción de IVA No Categorizado<br>según la RG 2126/2006.<br>Si <CbteTipo> es igual a 6, 7 u 8,<br><DocTipo> es 80 (CUIT), <DocNro> es<br>23000000000 (No Categorizado), la<br>suma de ImpNeto + ImpIVA es mayor<br>a 0 (cero), y el campo ImpTrib > 0,<br>debe informar el ID “13 – Percepción<br>de IVA No Categorizado“ en el array<br>de tributos con un importe mayor a 0<br>(cero)|



##### **Operatoria ante errores** 

Para la  operatoria del  método FECAESolicitar se describe la metodología sugerida ante rechazos / errores de los requerimiento  con múltiples comprobantes. 

Suponiendo  que se envían 100 comprobantes por  request y  el  mismo  es de Facturas A, punto  de venta 1 y los comprobantes son del  51 al  150, se nos plantean 3 situaciones. 

Aprobación total: donde, cada uno de  los 100  comprobantes fue aprobado 

Rechazo  total: se puede dar por  dos causas, una por problemas del emisor, y otra por el  rechazo del primer comprobante enviado en el bloque de comprobantes del detalle. En el primer caso el response contendrá en  el  tag Errors todas las causas invo- 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0077-00.png)


lucradas; en el  segundo  caso se incluirá el  tag Obs con el  motivo de rechazo u observación de los comprobantes. 

Rechazo parcial: se da cuando alguno de los comprobantes incluidos en el  request es rechazado. A modo  de ejemplo y con los parámetros antes descriptos,  se aprueban los comprobantes del  51 al 100, 101 saldrá rechazado y del 102 al  150 saldrá como no procesado; esto se debe a que como debe existir correlatividad numérica y fecha, ante una inconsistencia los comprobantes subsiguientes también se rechazaran. Si se diese este caso, y para proseguir con la autorización de comprobantes se deberá subsanar los errores del  102 y así  enviar un nuevo  request. 

Operatoria con errores de comunicación: 

En el diseño del WsfeV1 se ha previsto que –dada la complejidad actual de las comunicaciones- pueden ocurrir interrupciones en la comunicación entre el cliente y el WsfeV1 básicamente, el problema podría resumirse al siguiente escenario: el cliente envía una solicitud de CAE al WsfeV1 y se queda esperando una respuesta que no llega, hasta que transcurrido algún tiempo, se produce una condición de time-out. 

En ese caso, el usuario no sabrá si la solicitud le llegó al WsfeV1, este asignó el CAE y la falla de comunicación se produjo durante el retorno de la información, o bien si la falla ocurrió durante el envío de la solicitud y simplemente WsfeV1 nunca la recibió. 

En el segundo caso, con simplemente enviar la misma solicitud todo quedaría resuelto, pero en el primer caso, si el cliente envía la misma nueva solicitud de CAE para la misma factura, WsfeV1 devolvería un error de consecutividad puesto que en la base de datos de arca esa factura ya figura como emitida. 

Para estos casos, se utiliza el  método FECompConsultar, que dado  el tipo de comprobante, punto  de venta y numero  de comprobante, retorna toda la información enviada en  el  método  de autorización (FECAESolicitar)  más el  CAE, fecha de vencimiento  del  mismo. El WsfeV1 también ofrece mecanismo para la consulta del  último comprobante autorizado (FECompUltimoAutorizado). 

##### **Ejemplos** 

Ejemplo  1  -  Factura A con diferentes Alícuotas de IVA y Tributos sin errores 

Esquema de factura 

###### FEDetRequest 

|**Emisor**<br> **Sr Cliente (destinatario)**|**T**<br>|**ipo Factu**|**ra A**<br>|Pto Vta / Nro 0012-00000001<br>Fecha : 03 – Sep -2010<br>|
|---|---|---|---|---|
||**$ neto**<br>**%**|**IVA**|**$ IVA**|**$ totales**|
|item1|100,00|21,0%|21,00|121|
|item2|50,00|10,5%|5,25|52,25|
|<Tributos>|||||
|**Tributos**|**Base**|**%**|**Importe**||




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0078-00.png)


|Base imponible|150,00|5,2<br>7,8|||
|---|---|---|---|---|
|**Totales**|$ 150,00|$ 26,25|$   7,80|$ 184,05|
||<ImpNeto>|<ImpIVA>|<ImpTrib>|<ImpTotal>|
|**Moneda**|PES||||
|**Tipo  de cambio**|1||||



###### **REQUEST** 

`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ar="http://ar.gov.afip.dif.FEV1/">` <mark>`<soapenv:Header/> <soapenv:Body> <ar:FECAESolicitar> <!--Optional:--> <ar:Auth> <ar:Token>PD94…..</ar:Token> <ar:Sign>tYft0….....</ar:Sign> <ar:Cuit>33693450239</ar:Cuit> </ar:Auth> <ar:FeCAEReq> <ar:FeCabReq> <ar:CantReg>`</mark> **<mark>`1`</mark>** <mark>`</ar:CantReg> <ar:PtoVta>`</mark> **<mark>`12`</mark>** <mark>`</ar:PtoVta> <ar:CbteTipo>`</mark> **<mark>`1`</mark>** <mark>`</ar:CbteTipo>` </mark> <mark>`FACTURA A </ar:FeCabReq> <ar:FeDetReq> <ar:FECAEDetRequest> <ar:Concepto>`</mark> **<mark>`1`</mark>** <mark>`</ar:Concepto>` </mark> <mark>`Productos <ar:DocTipo>`</mark> **<mark>`80`</mark>** <mark>`</ar:DocTipo>` </mark> <mark>`CUIT <ar:DocNro>`</mark> **<mark>`20111111112`</mark>** <mark>`</ar:DocNro> <ar:CbteDesde>`</mark> **<mark>`1`</mark>** <mark>`</ar:CbteDesde> <ar:CbteHasta>`</mark> **<mark>`1`</mark>** <mark>`</ar:CbteHasta> <ar:CbteFch>`</mark> **<mark>`20100903`</mark>** <mark>`</ar:CbteFch> <ar:ImpTotal>`</mark> **<mark>`184.05`</mark>** <mark>`</ar:ImpTotal> <ar:ImpTotConc>`</mark> **<mark>`0`</mark>** <mark>`</ar:ImpTotConc> <ar:ImpNeto>`</mark> **<mark>`150`</mark>** <mark>`</ar:ImpNeto> <ar:ImpOpEx>`</mark> **<mark>`0`</mark>** <mark>`</ar:ImpOpEx> <ar:ImpTrib>`</mark> **<mark>`7.8`</mark>** <mark>`</ar:ImpTrib> <ar:ImpIVA>`</mark> **<mark>`26.25`</mark>** <mark>`</ar:ImpIVA> <ar:FchServDesde></ar:FchServDesde> <ar:FchServHasta></ar:FchServHasta> <ar:FchVtoPago></ar:FchVtoPago> <ar:MonId>`</mark> **<mark>`PES`</mark>** <mark>`</ar:MonId> <ar:MonCotiz>`</mark> **<mark>`1`</mark>** <mark>`</ar:MonCotiz>`</mark> `<ar:CondicionIVAReceptorId>1</ar:CondicionIVAReceptorId>` <mark>`<ar:Tributos> <ar:Tributo> <ar:Id>`</mark> **<mark>`99`</mark>** <mark>`</ar:Id>`</mark> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0079-00.png)


<mark>`<ar:Desc>`</mark> **<mark>`Impuesto Municipal Matanza`</mark>** <mark>`</ar:Desc> <ar:BaseImp>`</mark> **<mark>`150`</mark>** <mark>`</ar:BaseImp> <ar:Alic>`</mark> **<mark>`5.2`</mark>** <mark>`</ar:Alic> <ar:Importe>`</mark> **<mark>`7.8`</mark>** <mark>`</ar:Importe> </ar:Tributo> </ar:Tributos> <ar:Iva> <ar:AlicIva> <ar:Id>`</mark> **<mark>`5`</mark>** <mark>`</ar:Id>` </mark> <mark>`21% <ar:BaseImp>`</mark> **<mark>`100`</mark>** <mark>`</ar:BaseImp> <ar:Importe>`</mark> **<mark>`21`</mark>** <mark>`</ar:Importe> </ar:AlicIva> <ar:AlicIva> <ar:Id>`</mark> **<mark>`4`</mark>** <mark>`</ar:Id>` </mark> <mark>`10.5% <ar:BaseImp>`</mark> **<mark>`50`</mark>** <mark>`</ar:BaseImp> <ar:Importe>`</mark> **<mark>`5.25`</mark>** <mark>`</ar:Importe> </ar:AlicIva> </ar:Iva> </ar:FECAEDetRequest> </ar:FeDetReq> </ar:FeCAEReq> </ar:FECAESolicitar> </soapenv:Body> </soapenv:Envelope>`</mark> 

###### **RESPONSE** 

`<soap:Envelope xmlns:soap=”http://www.w3.org/2003/05/soap-envelope” xmlns:ar=”http://ar.gov.afip.dif.fev1/”>` <mark>`<soap:Header/> <soap:Body> <FECAESolicitarResponse> <FECAESolicitarResult> <FeCabResp> <PtoVta>`</mark> **<mark>`12`</mark>** <mark>`</PtoVta> <CbteTipo>`</mark> **<mark>`1`</mark>** <mark>`</CbteTipo>` </mark> <mark>`FACTURA A <FchProceso>`</mark> **<mark>`20100902`</mark>** <mark>`</FchProceso> <CantReg>`</mark> **<mark>`1`</mark>** <mark>`</CantReg>`</mark> `<Resultado>` **`A`** `</Resultado>`  <mark>`A=APROBADO, R=RECHAZADO, P=PARCIAL <Reproceso>N</Reproceso> </FeCabResp> <FeDetResp> <FECAEDetResponse> <Concepto>`</mark> **<mark>`1`</mark>** <mark>`</Concepto> <DocTipo>`</mark> **<mark>`80`</mark>** <mark>`</DocTipo>` </mark> <mark>`CUIT <DocNro>`</mark> **<mark>`20111111112`</mark>** <mark>`</DocNro> <CbteDesde>`</mark> **<mark>`1`</mark>** <mark>`</CbteDesde> <CbteHasta>`</mark> **<mark>`1`</mark>** <mark>`</CbteHasta> <CbteFch>`</mark> **<mark>`20100903`</mark>** <mark>`</CbteFch> <Resultado>`</mark> **<mark>`A`</mark>** <mark>`</Resultado> <CAE>`</mark> **<mark>`41124578989845`</mark>** <mark>`</CAE> <CAEFchVto>`</mark> **<mark>`20100913`</mark>** <mark>`</CAEFchVto> </FECAEDetResponse> </FeDetResp> </FECAESolicitarResult>`</mark> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0080-00.png)


```
      </FECAESolicitarResponse>
   </soap:Body>
</soap:Envelope>
```

Ejemplo  2  -  Envío  con 2  Facturas A con errores parciales (a nivel  FEDetRequest). 

###### **REQUEST** 

`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ar="http://ar.gov.afip.dif.FEV1/">` <mark>`<soapenv:Header/> <soapenv:Body> <ar:FECAESolicitar> <!--Optional:--> <ar:Auth> <ar:Token>`</mark> **<mark>`PD94…..`</mark>** <mark>`</ar:Token> <ar:Sign>`</mark> **<mark>`tYft0….....`</mark>** <mark>`</ar:Sign> <ar:Cuit>`</mark> **<mark>`33693450239`</mark>** <mark>`</ar:Cuit> </ar:Auth> <ar:FeCAEReq> <ar:FeCabReq> <ar:CantReg>`</mark> **<mark>`2`</mark>** <mark>`</ar:CantReg> <ar:PtoVta>`</mark> **<mark>`12`</mark>** <mark>`</ar:PtoVta> <ar:CbteTipo>`</mark> **<mark>`1`</mark>** <mark>`</ar:CbteTipo>` </mark> <mark>`FACTURA A </ar:FeCabReq> <ar:FeDetReq> <ar:FECAEDetRequest> <ar:Concepto>`</mark> **<mark>`1`</mark>** <mark>`</ar:Concepto>` </mark> <mark>`Productos <ar:DocTipo>`</mark> **<mark>`80`</mark>** <mark>`</ar:DocTipo>` </mark> <mark>`CUIT <ar:DocNro>`</mark> **<mark>`20111111112`</mark>** <mark>`</ar:DocNro> <ar:CbteDesde>`</mark> **<mark>`2`</mark>** <mark>`</ar:CbteDesde> <ar:CbteHasta>`</mark> **<mark>`2`</mark>** <mark>`</ar:CbteHasta> <ar:CbteFch>`</mark> **<mark>`20100903`</mark>** <mark>`</ar:CbteFch> <ar:ImpTotal>`</mark> **<mark>`184.05`</mark>** <mark>`</ar:ImpTotal> <ar:ImpTotConc>`</mark> **<mark>`0`</mark>** <mark>`</ar:ImpTotConc> <ar:ImpNeto>`</mark> **<mark>`150`</mark>** <mark>`</ar:ImpNeto> <ar:ImpOpEx>`</mark> **<mark>`0`</mark>** <mark>`</ar:ImpOpEx> <ar:ImpTrib>`</mark> **<mark>`7.8`</mark>** <mark>`</ar:ImpTrib> <ar:ImpIVA>`</mark> **<mark>`26.25`</mark>** <mark>`</ar:ImpIVA> <ar:FchServDesde></ar:FchServDesde> <ar:FchServHasta></ar:FchServHasta> <ar:FchVtoPago></ar:FchVtoPago> <ar:MonId>`</mark> **<mark>`PES`</mark>** <mark>`</ar:MonId> <ar:MonCotiz>`</mark> **<mark>`1`</mark>** <mark>`</ar:MonCotiz>`</mark> `<ar:CondicionIVAReceptorId>1</ar:CondicionIVAReceptorId>` <mark>`<ar:Tributos> <ar:Tributo> <ar:Id>`</mark> **<mark>`99`</mark>** <mark>`</ar:Id> <ar:Desc>`</mark> **<mark>`Impuesto Municipal Matanza`</mark>** <mark>`</ar:Desc> <ar:BaseImp>`</mark> **<mark>`150`</mark>** <mark>`</ar:BaseImp> <ar:Alic>`</mark> **<mark>`5.2`</mark>** <mark>`</ar:Alic> <ar:Importe>`</mark> **<mark>`7.8`</mark>** <mark>`</ar:Importe> </ar:Tributo> </ar:Tributos>`</mark> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0081-00.png)


<mark>`<ar:Iva> <ar:AlicIva> <ar:Id>`</mark> **<mark>`5`</mark>** <mark>`</ar:Id>` </mark> <mark>`21% <ar:BaseImp>`</mark> **<mark>`100`</mark>** <mark>`</ar:BaseImp> <ar:Importe>`</mark> **<mark>`21`</mark>** <mark>`</ar:Importe> </ar:AlicIva> <ar:AlicIva> <ar:Id>`</mark> **<mark>`4`</mark>** <mark>`</ar:Id>` </mark> <mark>`10.5% <ar:BaseImp>`</mark> **<mark>`50`</mark>** <mark>`</ar:BaseImp> <ar:Importe>`</mark> **<mark>`5.25`</mark>** <mark>`</ar:Importe> </ar:AlicIva> </ar:Iva> </ar:FECAEDetRequest> <ar:FECAEDetRequest> <ar:Concepto>`</mark> **<mark>`1`</mark>** <mark>`</ar:Concepto>` </mark> <mark>`Productos <ar:DocTipo>`</mark> **<mark>`80`</mark>** <mark>`</ar:DocTipo>` </mark> <mark>`CUIT`</mark> `<ar:DocNro>` **`10222222222`** `</ar:DocNro>` <mark></mark> <mark>`no existente en Padrón arca <ar:CbteDesde>`</mark> **<mark>`4`</mark>** <mark>`</ar:CbteDesde> <ar:CbteHasta>`</mark> **<mark>`4`</mark>** <mark>`</ar:CbteHasta> <ar:CbteFch>`</mark> **<mark>`20100901`</mark>** <mark>`</ar:CbteFch> <ar:ImpTotal>`</mark> **<mark>`184.05`</mark>** <mark>`</ar:ImpTotal> <ar:ImpTotConc>`</mark> **<mark>`0`</mark>** <mark>`</ar:ImpTotConc> <ar:ImpNeto>`</mark> **<mark>`150`</mark>** <mark>`</ar:ImpNeto> <ar:ImpOpEx>`</mark> **<mark>`0`</mark>** <mark>`</ar:ImpOpEx> <ar:ImpTrib>`</mark> **<mark>`7.8`</mark>** <mark>`</ar:ImpTrib> <ar:ImpIVA>`</mark> **<mark>`26.25`</mark>** <mark>`</ar:ImpIVA> <ar:FchServDesde></ar:FchServDesde> <ar:FchServHasta></ar:FchServHasta> <ar:FchVtoPago></ar:FchVtoPago> <ar:MonId>`</mark> **<mark>`PES`</mark>** <mark>`</ar:MonId> <ar:MonCotiz>`</mark> **<mark>`1`</mark>** <mark>`</ar:MonCotiz>`</mark> `<ar:CondicionIVAReceptorId>1</ar:CondicionIVAReceptorId>` <mark>`<ar:Tributos> <ar:Tributo> <ar:Id>`</mark> **<mark>`99`</mark>** <mark>`</ar:Id> <ar:Desc>`</mark> **<mark>`Impuesto Municipal Matanza`</mark>** <mark>`</ar:Desc> <ar:BaseImp>`</mark> **<mark>`150`</mark>** <mark>`</ar:BaseImp> <ar:Alic>`</mark> **<mark>`5.2`</mark>** <mark>`</ar:Alic> <ar:Importe>`</mark> **<mark>`7.8`</mark>** <mark>`</ar:Importe> </ar:Tributo> </ar:Tributos> <ar:Iva> <ar:AlicIva> <ar:Id>`</mark> **<mark>`5`</mark>** <mark>`</ar:Id>` </mark> <mark>`21% <ar:BaseImp>`</mark> **<mark>`100`</mark>** <mark>`</ar:BaseImp> <ar:Importe>`</mark> **<mark>`21`</mark>** <mark>`</ar:Importe> </ar:AlicIva> <ar:AlicIva> <ar:Id>`</mark> **<mark>`4`</mark>** <mark>`</ar:Id>` </mark> <mark>`10.5% <ar:BaseImp>`</mark> **<mark>`50`</mark>** <mark>`</ar:BaseImp> <ar:Importe>`</mark> **<mark>`5.25`</mark>** <mark>`</ar:Importe> </ar:AlicIva> </ar:Iva> </ar:FECAEDetRequest> </ar:FeDetReq> </ar:FeCAEReq>`</mark> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0082-00.png)


```
      </ar:FECAESolicitar>
   </soapenv:Body>
</soapenv:Envelope>
```

###### **RESPONSE** 

`<soap:Envelope xmlns:soap=”http://www.w3.org/2003/05/soap-envelope” xmlns:ar=”http://ar.gov.afip.dif.fev1/”>` <mark>`<soap:Header/> <soap:Body> <FECAESolicitarResponse> <FECAESolicitarResult> <FeCabResp> <CantReg>`</mark> **<mark>`2`</mark>** <mark>`</CantReg> <PtoVta>`</mark> **<mark>`12`</mark>** <mark>`</PtoVta> <CbteTipo>`</mark> **<mark>`1`</mark>** <mark>`</CbteTipo>` </mark> <mark>`FACTURA A <FchProceso>`</mark> **<mark>`20100902`</mark>** <mark>`</FchProceso>`</mark> `<Resultado>` **`P`** `</Resultado>` <mark></mark> <mark>`A=APROBADO, R=RECHAZADO, P=PARCIAL <Reproceso>N</Reproceso> </FeCabResp> <FeDetResp> <FECAEDetResponse> <Concepto>`</mark> **<mark>`1`</mark>** <mark>`</Concepto> <DocTipo>`</mark> **<mark>`80`</mark>** <mark>`</DocTipo>` </mark> <mark>`CUIT <DocNro>`</mark> **<mark>`20111111112`</mark>** <mark>`</DocNro> <CbteDesde>`</mark> **<mark>`2`</mark>** <mark>`</CbteDesde> <CbteHasta>`</mark> **<mark>`2`</mark>** <mark>`</CbteHasta> <CbteFch>`</mark> **<mark>`20100903`</mark>** <mark>`</CbteFch> <Resultado>`</mark> **<mark>`A`</mark>** <mark>`</Resultado> <CAE>`</mark> **<mark>`41124599989845`</mark>** <mark>`</CAE> <CAEFchVto>`</mark> **<mark>`20100913`</mark>** <mark>`</CAEFchVto> </FECAEDetResponse> <FECAEDetResponse> <Concepto>`</mark> **<mark>`1`</mark>** <mark>`</Concepto> <DocTipo>`</mark> **<mark>`80`</mark>** <mark>`</DocTipo>` </mark> <mark>`CUIT <DocNro>`</mark> **<mark>`10222222222`</mark>** <mark>`</DocNro> <CbteDesde>`</mark> **<mark>`4`</mark>** <mark>`</CbteDesde> <CbteHasta>`</mark> **<mark>`4`</mark>** <mark>`</CbteHasta> <CbteFch>`</mark> **<mark>`20100901`</mark>** <mark>`</CbteFch> <Resultado>`</mark> **<mark>`R`</mark>** <mark>`</Resultado> <CAE></CAE>` </mark> <mark>`Sin CAE por  Rechazo <CAEFchVto></CAEFchVto> <Observaciones> <Obs> <Code>`</mark> **<mark>`10030`</mark>** <mark>`</Code>`</mark> `<Msg>` **`Cuit 10222222222 no registrada en  padrón arca`** `</Msg>` <mark>`</Obs> <Obs> <Code>`</mark> **<mark>`10016`</mark>** <mark>`</Code>`</mark> `<Msg>` **`comp. 4 no coincide con el  próximo a autorizar`** `</Msg>` <mark>`</Obs> </Observaciones> </FECAEDetResponse>`</mark> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0083-00.png)


```
            </FeDetResp>
         </FECAESolicitarResult>
      </FECAESolicitarResponse>
   </soap:Body>
</soap:Envelope>
```

Ejemplo  3  -  Envio  con 1  Facturas A con errores generales (a nivel de FeCAEReq). 

###### **REQUEST** 

`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ar="http://ar.gov.afip.dif.FEV1/">` <mark>`<soapenv:Header/> <soapenv:Body> <ar:FECAESolicitar> <!--Optional:--> <ar:Auth> <ar:Token>`</mark> **<mark>`PD94…..`</mark>** <mark>`</ar:Token> <ar:Sign>`</mark> **<mark>`tYft0….....</ar:`</mark>** <mark>`Sign> <ar:Cuit>`</mark> **<mark>`33693450239`</mark>** <mark>`</ar:Cuit> </ar:Auth> <ar:FeCAEReq> <ar:FeCabReq> <ar:CantReg>`</mark> **<mark>`2`</mark>** <mark>`</ar:CantReg> <ar:PtoVta>`</mark> **<mark>`15`</mark>** <mark>`</ar:PtoVta> <ar:CbteTipo>`</mark> **<mark>`1`</mark>** <mark>`</ar:CbteTipo>` </mark> <mark>`FACTURA A </ar:FeCabReq> <ar:FeDetReq> <ar:FECAEDetRequest> <ar:Concepto>`</mark> **<mark>`1`</mark>** <mark>`</ar:Concepto>` </mark> <mark>`Productos <ar:DocTipo>`</mark> **<mark>`80`</mark>** <mark>`</ar:DocTipo>` </mark> <mark>`CUIT <ar:DocNro>`</mark> **<mark>`20111111112`</mark>** <mark>`</ar:DocNro> <ar:CbteDesde>`</mark> **<mark>`1`</mark>** <mark>`</ar:CbteDesde> <ar:CbteHasta>`</mark> **<mark>`1`</mark>** <mark>`</ar:CbteHasta> <ar:CbteFch>`</mark> **<mark>`20100903`</mark>** <mark>`</ar:CbteFch> <ar:ImpTotal>`</mark> **<mark>`184.05`</mark>** <mark>`</ar:ImpTotal> <ar:ImpTotConc>`</mark> **<mark>`0`</mark>** <mark>`</ar:ImpTotConc> <ar:ImpNeto>`</mark> **<mark>`150`</mark>** <mark>`</ar:ImpNeto> <ar:ImpOpEx>`</mark> **<mark>`0`</mark>** <mark>`</ar:ImpOpEx> <ar:ImpTrib>`</mark> **<mark>`7.8`</mark>** <mark>`</ar:ImpTrib> <ar:ImpIVA>`</mark> **<mark>`26.25`</mark>** <mark>`</ar:ImpIVA> <ar:FchServDesde></ar:FchServDesde> <ar:FchServHasta></ar:FchServHasta> <ar:FchVtoPago></ar:FchVtoPago> <ar:MonId>`</mark> **<mark>`PES`</mark>** <mark>`</ar:MonId> <ar:MonCotiz>`</mark> **<mark>`1`</mark>** <mark>`</ar:MonCotiz>`</mark> `<ar:CondicionIVAReceptorId>1</ar:CondicionIVAReceptorId>` <mark>`<ar:Tributos> <ar:Tributo> <ar:Id>`</mark> **<mark>`99`</mark>** <mark>`</ar:Id> <ar:Desc>`</mark> **<mark>`Impuesto Municipal Matanza`</mark>** <mark>`</ar:Desc> <ar:BaseImp>`</mark> **<mark>`150`</mark>** <mark>`</ar:BaseImp>`</mark> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0084-00.png)


<mark>`<ar:Alic>`</mark> **<mark>`5.2`</mark>** <mark>`</ar:Alic> <ar:Importe>`</mark> **<mark>`7.8`</mark>** <mark>`</ar:Importe> </ar:Tributo> </ar:Tributos> <ar:Iva> <ar:AlicIva> <ar:Id>`</mark> **<mark>`5`</mark>** <mark>`</ar:Id>` </mark> <mark>`21% <ar:BaseImp>`</mark> **<mark>`100`</mark>** <mark>`</ar:BaseImp> <ar:Importe>`</mark> **<mark>`21`</mark>** <mark>`</ar:Importe> </ar:AlicIva> <ar:AlicIva> <ar:Id>`</mark> **<mark>`4`</mark>** <mark>`</ar:Id>` </mark> <mark>`10.5% <ar:BaseImp>`</mark> **<mark>`50`</mark>** <mark>`</ar:BaseImp> <ar:Importe>`</mark> **<mark>`5.25`</mark>** <mark>`</ar:Importe> </ar:AlicIva> </ar:Iva> </ar:FECAEDetRequest> </ar:FeDetReq> </ar:FeCAEReq> </ar:FECAESolicitar> </soapenv:Body> </soapenv:Envelope>`</mark> 

###### **RESPONSE** 

`<soap:Envelope xmlns:soap=”http://www.w3.org/2003/05/soap-envelope” xmlns:ar=”http://ar.gov.afip.dif.fev1/”>` <mark>`<soap:Header/> <soap:Body> <FECAESolicitarResponse> <FECAESolicitarResult> <FeCabResp> <CantReg>`</mark> **<mark>`2`</mark>** <mark>`</CantReg> <PtoVta>`</mark> **<mark>`15`</mark>** <mark>`</PtoVta> <CbteTipo>`</mark> **<mark>`1`</mark>** <mark>`</CbteTipo>` </mark> <mark>`FACTURA A <FchProceso>`</mark> **<mark>`20100902`</mark>** <mark>`</FchProceso>`</mark> `<Resultado>` **`R`** `</Resultado>` <mark></mark> <mark>`A=APROBADO, R=RECHAZADO, P=PARCIAL <Reproceso>N</Reproceso> </FeCabResp> <Errors> <Err> <Code>`</mark> **<mark>`10002`</mark>** <mark>`</Code>`</mark> `<Msg>` **`No coincide la cantidad de registros informadas con la cantidad real enviada`** `</Msg>` <mark>`</Err> <Err> <Code>`</mark> **<mark>`1005`</mark>** <mark>`</Code>`</mark> `<Msg>` **`El punto  de venta no se encuentra empadronado`** `</Msg>` <mark>`</Err> </Errors> </FECAESolicitarResult> </FECAESolicitarResponse>`</mark> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0085-00.png)


```
   </soap:Body>
</soap:Envelope>
```

Ejemplo  4  -  Envio  con 1  Factura Tipo 49 – Bienes Usados para emisor RI con errores  (a nivel de FeCAEReq). 

###### **REQUEST** 

`<soapenv:Envelope xmlns:soapenv=”http://schemas.xmlsoap.org/soap/envelope/” xmlns:ar=”http://ar.gov.afip.dif.FEV1/”>` <mark>`<soapenv:Header/> <soapenv:Body> <ar:FECAESolicitar> <ar:Auth> <ar:Token>PD94…..</ar:Token> <ar:Sign>tYft0….....</ar:Sign> <ar:Cuit>23000000004</ar:Cuit> </ar:Auth> <ar:FeCAEReq> <ar:FeCabReq> <ar:CantReg>1</ar:CantReg> <ar:PtoVta>15</ar:PtoVta> <ar:CbteTipo>49</ar:CbteTipo>` </mark> <mark>`BIENES USADOS </ar:FeCabReq> <ar:FeDetReq> <ar:FECAEDetRequest> <ar:Concepto>2</ar:Concepto>` </mark> <mark>`Servicios <ar:DocTipo>80</ar:DocTipo>` </mark> <mark>`CUIT <ar:DocNro>20111111112</ar:DocNro> <ar:CbteDesde>1</ar:CbteDesde> <ar:CbteHasta>1</ar:CbteHasta> <ar:CbteFch>20130708</ar:CbteFch> <ar:ImpTotal>1605</ar:ImpTotal> <ar:ImpTotConc>1000</ar:ImpTotConc> <ar:ImpNeto>500</ar:ImpNeto> <ar:ImpOpEx>0</ar:ImpOpEx> <ar:ImpTrib>0</ar:ImpTrib> <ar:ImpIVA>105</ar:ImpIVA> <ar:FchServDesde>20130708</ar:FchServDesde> <ar:FchServHasta>20130708</ar:FchServHasta> <ar:FchVtoPago>20130708</ar:FchVtoPago> <ar:MonId>PES</ar:MonId> <ar:MonCotiz>1</ar:MonCotiz>`</mark> `<ar:CondicionIVAReceptorId>1</ar:CondicionIVAReceptorId>` <mark>`<ar:Iva> <ar:AlicIva> <ar:Id>5</ar:Id>` </mark> <mark>`21% <ar:BaseImp>500</ar:BaseImp> <ar:Importe>105</ar:Importe> </ar:AlicIva> </ar:Iva> </ar:FECAEDetRequest> </ar:FeDetReq> </ar:FeCAEReq>`</mark> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0086-00.png)


```
      </ar:FECAESolicitar>
   </soapenv:Body>
</soapenv:Envelope>
```

###### **RESPONSE** 

```
<soap:Envelope xmlns:soap=”http://www.w3.org/2003/05/soap-envelope”
xmlns:ar=”http://ar.gov.afip.dif.FEV1/”>
   <soap:Header/>
   <soap:Body>
      <FECAESolicitarResponse>
         <FECAESolicitarResult>
            <FeCabResp>
               <Cuit>23000000004</Cuit>
               <PtoVta>15</PtoVta>
               <CbteTipo>49</CbteTipo>
               <FchProceso>20130708124213</FchProceso>
               <CantReg>1</CantReg>
               <Resultado>R</Resultado>
               <Reproceso>N</Reproceso>
            </FeCabResp>
            <FeDetResp>
               <FECAEDetResponse>
                  <Concepto>2</Concepto>
                  <DocTipo>80</DocTipo>
                  <DocNro>30000000007</DocNro>
                  <CbteDesde>1</CbteDesde>
                  <CbteHasta>1</CbteHasta>
                  <CbteFch>20130708</CbteFch>
                  <Resultado>R</Resultado>
                  <Observaciones>
                     <Obs>
                        <Code>10030</Code>
                        <Msg>Para comprobantes de Bienes Usados, Con-
cepto debe ser igual a 1 – PRODUCTOS</Msg>
                     </Obs>
                     <Obs>
                        <Code>10076</Code>
                        <Msg>Si el comprobante es CbteTipo = 49
(Bienes Usados), es obligatorio informar opcionales. Ver método FEPa-
ramGetTiposOpcional()</Msg>
                     </Obs>
                  </Observaciones>
                  <CAE/>
                  <CAEFchVto/>
               </FECAEDetResponse>
            </FeDetResp>
         </FECAESolicitarResult>
      </FECAESolicitarResponse>
   </soap:Body>
</soap:Envelope>
```

Ejemplo  5  -  Envio  con 1  Factura Tipo 49 – Bienes Usados para emisor RI. 

**REQUEST** 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0087-00.png)


`<soapenv:Envelope xmlns:soapenv=”http://schemas.xmlsoap.org/soap/envelope/” xmlns:ar=”http://ar.gov.afip.dif.FEV1/”>` <mark>`<soapenv:Header/> <soapenv:Body> <ar:FECAESolicitar> <!--Optional:--> <ar:Auth> <ar:Token>PD94…..</ar:Token> <ar:Sign>tYft0….....</ar:Sign> <ar:Cuit>23000000004</ar:Cuit> </ar:Auth> <!--Optional:--> <ar:FeCAEReq> <!--Optional:--> <ar:FeCabReq> <ar:CantReg>1</ar:CantReg> <ar:PtoVta>1114</ar:PtoVta> <ar:CbteTipo>49</ar:CbteTipo> </ar:FeCabReq> <!--Optional:--> <ar:FeDetReq> <ar:FECAEDetRequest> <ar:Concepto>1</ar:Concepto> <ar:DocTipo>80</ar:DocTipo> <ar:DocNro>30000000007</ar:DocNro> <ar:CbteDesde>6</ar:CbteDesde> <ar:CbteHasta>6</ar:CbteHasta> <!–Optional:` </mark> <mark>`<ar:CbteFch>20130720</ar:CbteFch> <ar:ImpTotal>1605</ar:ImpTotal> <ar:ImpTotConc>1000</ar:ImpTotConc> <ar:ImpNeto>500</ar:ImpNeto> <ar:ImpOpEx>0</ar:ImpOpEx> <ar:ImpTrib>0</ar:ImpTrib> <ar:ImpIVA>105</ar:ImpIVA> <ar:MonId>PES</ar:MonId> <ar:MonCotiz>1</ar:MonCotiz>`</mark> `<ar:CondicionIVAReceptorId>1</ar:CondicionIVAReceptorId>` <mark>`<ar:Iva> <ar:AlicIva> <ar:Id>5</ar:Id> <ar:BaseImp>500</ar:BaseImp> <ar:Importe>105</ar:Importe> </ar:AlicIva> </ar:Iva> <ar:Opcionales> <ar:Opcional> <ar:Id>91</ar:Id> <ar:Valor>87` Nerina</mark> <mark>`Soledad Estela</ar:Valor> </ar:Opcional> <ar:Opcional> <ar:Id>93</ar:Id>`</mark> `<ar:Valor>Libertad 3333 Torre A – CABA – Argentina</ar:Valor>` <mark>`</ar:Opcional>`</mark> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0088-00.png)


```
                  </ar:Opcionales>
                </ar:FECAEDetRequest>
            </ar:FeDetReq>
         </ar:FeCAEReq>
      </ar:FECAESolicitar>
   </soapenv:Body>
</soapenv:Envelope>
```

###### **RESPONSE** 

```
<soap:Envelope xmlns:soap=”http://schemas.xmlsoap.org/soap/envelope/”
xmlns:xsi=”http://www.w3.org/2001/XMLSchema-instance”
xmlns:xsd=”http://www.w3.org/2001/XMLSchema”>
   <soap:Body>
      <FECAESolicitarResponse xmlns=”http://ar.gov.afip.dif.FEV1/”>
         <FECAESolicitarResult>
            <FeCabResp>
               <Cuit>23000000004</Cuit>
               <PtoVta>1114</PtoVta>
               <CbteTipo>49</CbteTipo>
               <FchProceso>20130715114927</FchProceso>
               <CantReg>1</CantReg>
               <Resultado>A</Resultado>
               <Reproceso>N</Reproceso>
            </FeCabResp>
            <FeDetResp>
               <FECAEDetResponse>
                  <Concepto>1</Concepto>
                  <DocTipo>80</DocTipo>
                  <DocNro>30000000007</DocNro>
                  <CbteDesde>5</CbteDesde>
                  <CbteHasta>5</CbteHasta>
                  <CbteFch>20130720</CbteFch>
                  <Resultado>A</Resultado>
                  <CAE>63288001286615</CAE>
                  <CAEFchVto>20130730</CAEFchVto>
               </FECAEDetResponse>
            </FeDetResp>
         </FECAESolicitarResult>
      </FECAESolicitarResponse>
   </soap:Body>
</soap:Envelope>
```

Ejemplo  6  -  Envio  con 1  Factura Tipo 49 – Bienes Usados para emisor Monotributista. 

###### **REQUEST** 

```
<soapenv:Envelope
xmlns:soapenv=”http://schemas.xmlsoap.org/soap/envelope/”
xmlns:ar=”http://ar.gov.afip.dif.FEV1/”>
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECAESolicitar>
       <!--Optional:-->
          <ar:Auth>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0089-00.png)


```
            <ar:Token>PD94…..</ar:Token>
             <ar:Sign>tYft0….....</ar:Sign>
            <ar:Cuit>23000000004</ar:Cuit>
         </ar:Auth>
             <!--Optional:-->
         <ar:FeCAEReq>
              <!--Optional:-->
         <ar:FeCabReq>
               <ar:CantReg>1</ar:CantReg>
               <ar:PtoVta>2</ar:PtoVta>
               <ar:CbteTipo>49</ar:CbteTipo>
            </ar:FeCabReq>
              <!--Optional:-->
            <ar:FeDetReq>
               <!–-Zero or more repetitions:-->
               <ar:FECAEDetRequest>
                  <ar:Concepto>1</ar:Concepto>
                  <ar:DocTipo>91</ar:DocTipo>
                  <ar:DocNro>11111111111</ar:DocNro>
                  <ar:CbteDesde>1</ar:CbteDesde>
                  <ar:CbteHasta>1</ar:CbteHasta>
                    <!--Optional:-->
                  <ar:CbteFch>20130715</ar:CbteFch>
                  <ar:ImpTotal>1500</ar:ImpTotal>
                  <ar:ImpTotConc>1000</ar:ImpTotConc>
                  <ar:ImpNeto>0</ar:ImpNeto>
                  <ar:ImpOpEx>0</ar:ImpOpEx>
                  <ar:ImpTrib>500</ar:ImpTrib>
                  <ar:ImpIVA>0</ar:ImpIVA>
                  <ar:MonId>PES</ar:MonId>
                  <ar:MonCotiz>1</ar:MonCotiz>
                  <ar:CondicionIVAReceptorId>1</ar:CondicionIVARecep-
torId>
                 <ar:Tributos>
                     <ar:Tributo>
                        <ar:Id>1</ar:Id>
                        <ar:Desc>2</ar:Desc>
                        <ar:BaseImp>1000</ar:BaseImp>
                        <ar:Alic>25</ar:Alic>
                        <ar:Importe>250</ar:Importe>
                     </ar:Tributo>
                     <ar:Tributo>
                        <ar:Id>2</ar:Id>
                        <ar:Desc>2</ar:Desc>
                        <ar:BaseImp>500</ar:BaseImp>
                        <ar:Alic>100</ar:Alic>
                        <ar:Importe>250</ar:Importe>
                     </ar:Tributo>
                  </ar:Tributos>
                  <ar:Opcionales>
                   <ar:Opcional>
                        <ar:Id>91</ar:Id>
                        <ar:Valor>Atilio Raúl Butaraco</ar:Valor>
                     </ar:Opcional>
                    <ar:Opcional>
                        <ar:Id>92</ar:Id>
                        <ar:Valor>225</ar:Valor>
                     </ar:Opcional>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0090-00.png)


```
                     <ar:Opcional>
                        <ar:Id>93</ar:Id>
                        <ar:Valor>Av. Benito Blanco 50 piso 3 – Cuidad
de Montevideo – Uruguay</ar:Valor>
                   </ar:Opcional>
                  </ar:Opcionales>
                </ar:FECAEDetRequest>
            </ar:FeDetReq>
         </ar:FeCAEReq>
      </ar:FECAESolicitar>
   </soapenv:Body>
</soapenv:Envelope>
```

###### **RESPONSE** 

```
<soap:Envelope xmlns:soap=”http://schemas.xmlsoap.org/soap/envelope/”
xmlns:xsi=”http://www.w3.org/2001/XMLSchema-instance”
xmlns:xsd=”http://www.w3.org/2001/XMLSchema”>
   <soap:Body>
      <FECAESolicitarResponse xmlns=”http://ar.gov.afip.dif.FEV1/”>
         <FECAESolicitarResult>
            <FeCabResp>
               <Cuit>23000000004</Cuit>
               <PtoVta>2</PtoVta>
               <CbteTipo>49</CbteTipo>
               <FchProceso>20130715130307</FchProceso>
               <CantReg>1</CantReg>
               <Resultado>A</Resultado>
               <Reproceso>N</Reproceso>
            </FeCabResp>
            <FeDetResp>
               <FECAEDetResponse>
                  <Concepto>1</Concepto>
                  <DocTipo>91</DocTipo>
                  <DocNro>11111111111</DocNro>
                  <CbteDesde>1</CbteDesde>
                  <CbteHasta>1</CbteHasta>
                  <CbteFch>20130715</CbteFch>
                  <Resultado>A</Resultado>
                  <CAE>63288001286628</CAE>
                  <CAEFchVto>20130725</CAEFchVto>
               </FECAEDetResponse>
            </FeDetResp>
         </FECAESolicitarResult>
      </FECAESolicitarResponse>
   </soap:Body>
</soap:Envelope>
```

#### **Método  de obtención de CAEA (FECAEASolicitar)** 

Esta operación permite solicitar un CAEA. El cliente envía el requerimiento, el cual es atendido por el WS, superadas las validaciones se otorgará un CAEA y su respectivo periodo de vigencia (fecha de validez desde y fecha de validez hasta). 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0091-00.png)


Podrá ser solicitado dentro de cada quincena y hasta  5 (cinco) días corridos anteriores al comienzo de cada quincena. Habrá dos quincenas, la primera abarca desde el primero hasta el quince de cada mes y la segunda desde el dieciséis hasta el último día del mes. 

##### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

`https://wswhomo.afip.gov.ar/wsfev1/service.asmx` <u>?op=</u> `FECAEASolicitar` 

##### **Mensaje de solicitud** 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECAEASolicitar>
           <ar:Auth>
            <ar:Token>string</ar:Token>
            <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
         <ar:Periodo>int</ar:Periodo>
         <ar:Orden>short</ar:Orden>
      </ar:FECAEASolicitar>
   </soapenv:Body>
</soapenv:Envelope>
```

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign y Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



|**Campo**||**Detalle**|**Obligatorio**|
|---|---|---|---|
|FeCAEAReq|Información del periodo y<br>solicitando|orden del CAEA que se está|S|



##### **FeCAEAReq:** 

|**Campo**|**Tipo**||**Detalle**|**Obligatorio**|
|---|---|---|---|---|
|Periodo|Int (6)|Periodo del CAEA.|(yyyymm)|S|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0092-00.png)


|Orden|Short (1)|Orden del CAEA dentro del periodo.<br>S|
|---|---|---|
|||Quincena 1, Quincena 2<br>|



##### **Mensaje de respuesta** 

Retorna los detalles de un CAEA autorizado. 

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap12:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-
instance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap12=”http://www.w3.org/2003/05/soap-envelope”>
  <soap12:Body>
    <FECAEASolicitarResponse xmlns=”http://ar.gov.afip.dif.FEV1/”>
      <FECAEASolicitarResult>
        <ResultGet>
          <CAEA>string</CAEA>
          <Periodo>int</Periodo>
          <Orden>short</Orden>
          <FchVigDesde>string</FchVigDesde>
          <FchVigHasta>string</FchVigHasta>
          <FchTopeInf>string</FchTopeInf>
          <FchProceso>string</FchProceso>
          <Observaciones>
            <Obs>
               <Code>int</Code>
               <Msg>string</ Msg>
            </Obs>
          </Observaciones>
        </ResultGet>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
      </FECAEASolicitarResult>
    </FECAEASolicitarResponse>
  </soapenv:Body>
</soap:Envelope>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0093-00.png)


##### Donde: 

##### **FECAEASolicitarResult** : 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|Información completa del  CAEA autorizado|S|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



##### **ResultGet:** está compuesto por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|CAEA|String (14)|Código de Autorización electrónico anticipado|N|
|Periodo|Int (6)|Periodo (yyyymm)|S|
|Orden|Short (1)|Orden. Quincena 1, quincena 2|S|
|FchVigDesde|String (8)|Fecha de vigencia de CAEA desde|N|
|FchVigHasta|String (8)|Fecha de vigencia de CAEA hasta|N|
|FchTopeInf|String (c8)|Fecha de tope para informar los<br>comprobantes vinculados al  CAEA|N|
|FchProceso|String (14)|Fecha de proceso, formato yyyymmddhhmiss|N|
|Observaciones|Array|Detalle de observaciones, del comprobante|N|



**Observaciones** : La estructura de datos Obs muestra el  detalle de observaciones para el CAEA generado; estará compuesta por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Code|Int (5)|Código  de observación|S|
|Msg|String (255)|Mensaje|S|



##### **Validaciones y errores** 

##### **Controles aplicados al elemento <FeCAEAReq>** 

##### **Validaciones Excluyentes** 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0094-00.png)


|**Campo /**<br>**Grupo**|**Código de**<br>**error**|**Descripción de la validación**|
|---|---|---|
|<Cuit>|15000|Campo  CUIT: Debe encontrarse activa en el Sistema Registral.|
|<Cuit>|15001|Campo  CUIT: Deberá estar registrado como Autoimpresor. Se<br>informa que esta validación quedará fuera de vigencia a partir del<br>01/06/2026.|
|<Cuit>|15003|Campo  CUIT: Deberá poseer al menos un punto de venta activo<br>correspondiente al régimen CAEA|
|<Periodo>|15004|Campo  Periodo: Debe tener el formato AAAAMM, donde AAAA<br>indica el año y MM el mes en números.|
|<Orden>|15005|Campo  Orden: Debe ser igual a 1 ó 2.|
|Fecha de envío|15006|Al momento de solicitar CAEA, la fecha de envío podrá ser desde<br>5 (cinco) días corridos anteriores al inicio de cada quincena  hasta<br>el último día de la misma quincena.|
|<Periodo> /<br><Orden>|15008|No debe existir un CAEA otorgado para la CUIT solicitante con<br>igual periodo y orden.|
|<Cuit>|15009|Campo  CUIT: Registra problemas de domicilio|
|||Campo  CUIT: Deberá estar inscripto  en alguno de los sig.<br>impuestos:|
|<Cuit>|15010|20 - MONOTRIBUTO<br>30 - IVA<br>32 - IVA EXENTO|
|<Cuit>|15011|Campo  CUIT: Deberá tener al menos una actividad económica<br>declarada|
|<Cuit>|15012|Campo  CUIT: Deberá estar empadronado en  el  régimen de<br>emisión de comprobantes electrónicos|
|<Cuit>|15016|Se recuerda que según la RG 5782/2025 el régimen de CAEA se<br>aplica exclusivamente a situaciones de contingencia, motivo por<br>el cual solo se permitirá su uso en domicilios que cuenten con al<br>menos un punto de venta activo bajo la modalidad CAE o<br>Controlador Fiscal de Nueva Tecnología como modalidad<br>principal.|



##### **Validaciones No Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Observ.**|**Descripción de la validación**|
|---|---|---|
|<Cuit>/|15014|El contribuyente registra incumplimientos en la rendición|
|||del régimen CAEA. La CUIT adeuda lapresentación de 2|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0095-00.png)


|**Campo / Grupo**|**Código de**<br>**Observ.**|**Descripción de la validación**|
|---|---|---|
|<Periodo> / <Orden>||quincenas consecutivas o 4 alternadas.<br>Retornará el listado de las rendiciones pendientes con el<br>siguiente formato "periodo;orden;puntoVenta".|
|<Cuit>|15015|Campo  CUIT: Registra problemas en el domicilio fiscal<br>electrónico. No se encuentra adherido.|
|<Cuit>|15017|Existen Puntos de Venta CAEA que no comparten domicilio<br>con algún Punto de Venta CAE o Controlador Fiscal que<br>actúe como modalidad principal. Se detallara un listado de<br>puntos de venta CAEA sin vinculación con un domicilio de<br>factura electrónica (CAE o Controlador Fiscal de Nueva<br>Tecnología).|
|<Cuit> / CbteFchHsGen|15018|Se recuerda que según la RG 5782/2025 el régimen de<br>CAEA resulta aplicable exclusivamente como modalidad de<br>emisión ante contingencias y las operaciones realizadas<br>deberán ser informadas, con indicación de la fecha y hora<br>de generación de los comprobantes emitidos.|
|<DocTipo> /<br><DocNro> / <Tributo>|1527|Falta informar en la sección Otros Tributos el tributo con ID<br>= 13 – Percepción de IVA No Categorizado según la RG<br>2126/2006.<br>Si <CbteTipo> es igual a 6, 7 u 8, <DocTipo> es 80 (CUIT),<br><DocNro> es 23000000000 (No Categorizado), la suma de<br>ImpNeto + ImpIVA es mayor a 0 (cero), y el campo ImpTrib<br>> 0, debe informar el ID “13 – Percepción de IVA No<br>Categorizado“ en el array de tributos con un importe mayor<br>a 0 (cero)|



##### **Ejemplo sin Observaciones:** 

##### **Request** 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECAEASolicitar>
         <!--Optional:-->
         <ar:Auth>
            <!--Optional:-->
            <ar:Token>un string</ar:Token>
             <ar:Sign>un string</ar:Sign>
            <ar:Cuit>33333333333</ar:Cuit>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0096-00.png)


```
         </ar:Auth>
         <ar:Periodo>201011</ar:Periodo>
         <ar:Orden>1</ar:Orden>
      </ar:FECAEASolicitar>
   </soapenv:Body>
</soapenv:Envelope>
```

##### **Response** 

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap12:Envelopexmlns:xsi=”http://www.w3.org/2001/
XMLSchema-instance”
xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap12=”http://www.w3.org/2003/05/soap-envelope”>
  <soap12:Body>
    <FECAEASolicitarResponse
xmlns=”http://ar.gov.afip.dif.FEV1/”>
      <FECAEASolicitarResult>
        <ResultGet>
          <CAEA>12345678901234</CAEA>
          <Periodo>201011</Periodo>
          <Orden>1</Orden>
          <FchVigDesde>20101101</FchVigDesde>
          <FchVigHasta>20101115</FchVigHasta>
          <FchTopeInf>20101215</FchTopeInf>
          <FchProceso>20101028</FchProceso>
        </ResultGet>
      </FECAEASolicitarResult>
    </FECAEASolicitarResponse>
  </soapenv:Body>
</soap:Envelope>
```

##### **Ejemplo  con observaciones:** 

##### **Request** 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECAEASolicitar>
         <!--Optional:-->
         <ar:Auth>
            <!--Optional:-->
            <ar:Token>un string</ar:Token>
             <ar:Sign>un string</ar:Sign>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0097-00.png)


```
            <ar:Cuit>33333333333</ar:Cuit>
         </ar:Auth>
         <ar:Periodo>201011</ar:Periodo>
         <ar:Orden>1</ar:Orden>
      </ar:FECAEASolicitar>
   </soapenv:Body>
</soapenv:Envelope>
```

##### **Response** 

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap12:Envelopexmlns:xsi=”http://www.w3.org/2001/
XMLSchema-instance”
xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap12=”http://www.w3.org/2003/05/soap-envelope”>
  <soap12:Body>
    <FECAEASolicitarResponse
xmlns=”http://ar.gov.afip.dif.FEV1/”>
      <FECAEASolicitarResult>
        <ResultGet>
          <CAEA>12345678901234</CAEA>
          <Periodo>201011</Periodo>
          <Orden>1</Orden>
          <FchVigDesde>20101101</FchVigDesde>
          <FchVigHasta>20101115</FchVigHasta>
          <FchTopeInf>20101215</FchTopeInf>
          <FchProceso>20101028</FchProceso>
          <Observaciones>
           <Obs>
           <Code>15015</Code>
           <Msg> Registra problemas en el domicilio fis-
cal electrónico. No se encuentra adherido </Msg>
           </Obs>
          </Observaciones>
        </ResultGet>
      </FECAEASolicitarResult>
    </FECAEASolicitarResponse>
  </soapenv:Body>
</soap:Envelope>
```

#### **Método  de consulta de CAEA (FECAEAConsultar)** 

Este método permite consultar la información correspondiente a un CAEA previamente otorgado para un periodo/orden. 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0098-00.png)


##### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

`https://wswhomo.afip.gov.ar/wsfev1/service.asmx` <u>?op=</u> `FECAEAConsultar` 

#### Mensaje de solicitud 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECAEAConsultar>
         <ar:Auth>
             <ar:Token>string</ar:Token>
            <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
         <ar:Periodo>int</ar:Periodo>
         <ar:Orden>short</ar:Orden>
      </ar:FECAEAConsultar>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de Token,<br>Sign y Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Periodo|int (6)|Periodo del CAEA.  (yyyymm)|S|
|Orden|short (1)|Orden del CAEA dentro del periodo. Quincena 1,<br>Quincena 2|S|



##### **Mensaje de respuesta** 

Retorna los detalles de los CAEA autorizados para el periodo y orden consultado. 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0099-00.png)


```
<?xml version=”1.0” encoding=”utf-8”?>
<soap12:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-
instance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap12=”http://www.w3.org/2003/05/soap-envelope”>
  <soap12:Body>
    <FECAEAConsultarResponse xmlns=”http://ar.gov.afip.dif.FEV1/”>
      <FECAEAConsultarResult>
        <ResultGet>
          <CAEA>string</CAEA>
          <Periodo>int</Periodo>
          <Orden>short </Orden>
          <FchVigDesde>string</FchVigDesde>
          <FchVigHasta>string</FchVigHasta>
          <FchTopeInf>string</FchTopeInf>
          <FchProceso>string</FchProceso>
          <Observaciones>
            <Obs>
               <Code>int</Code>
               <Msg>string</ Msg>
            </Obs>
          </Observaciones>
        </ResultGet>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
      </FECAEAConsultarResult>
    </FECAEAConsultarResponse>
  </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

FECAEAConsultarResult: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|Información completa de los CAEA Autorizados.|S|
|Errors|Información de errores detectados|N|



Events Información de eventos N 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0100-01.png)


**ResultGet:** Detalle de un CAEA válido;  esta compuesto por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|CAEA|String (14)|Código de Autorización electrónico anticipado|N|
|Periodo|Int (6)|Periodo (yyyymm)|S|
|Orden|Short (1)|Orden. Quincena 1, quincena 2|S|
|FchVigDesde|String (8)|Fecha de vigencia de CAEA desde|N|
|FchVigHasta|String (8)|Fecha de vigencia de CAEA hasta|N|
|FchTopeInf|String (8)|Fecha de tope para informar los<br>comprobantes vinculados al  CAEA|N|
|FchProceso|String (8)|Fecha de proceso|N|



##### **Validaciones, acciones y errores** 

**Controles aplicados al objeto** < **FECAEAConsultar>** 

##### **Validaciones Excluyentes** 

|**Campo /**<br>**Grupo**|**Código de**<br>**error**|**Descripción de la validación**|
|---|---|---|
|<Periodo>|15004|El valor indicado en el campo <Periodo> es obligatorio.. Debe<br>tener formato AAAAMM, donde AAAA indica el año y MM el mes<br>en números.|
|<Orden>|15005|El valor indicado en el campo <Orden> es obligatorio. Valores<br>permitidos 1 o 2.|



##### **Ejemplo:** 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECAEAConsultar>
         <ar:Auth>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0101-00.png)


```
             <ar:Token>un string</ar:Token>
            <ar:Sign>un string</ar:Sign>
            <ar:Cuit>33000000007</ar:Cuit>
         </ar:Auth>
         <ar:Periodo>201011</ar:Periodo>
         <ar:Orden>1</ar:Orden>
      </ar:FECAEAConsultar>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap12:Envelope
xmlns:xsi=”http://www.w3.org/2001/XMLSchema-instance”
xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap12=”http://www.w3.org/2003/05/soap-envelope”>
  <soap12:Body>
    <FECAEAConsultarResponse
xmlns=”http://ar.gov.afip.dif.FEV1/”>
      <FECAEAConsultarResult>
        <ResultGet>
          <CAEA>12345678901234</CAEA>
          <Periodo>201011</Periodo>
          <Orden>1</Orden>
          <FchVigDesde>20101101</FchVigDesde>
          <FchVigHasta>20101115</FchVigHasta>
          <FchTopeInf>20101215</FchTopeInf>
          <FchProceso>20101028</FchProceso>
        </ResultGet>
      </FECAEAConsultarResult>
    </FECAEAConsultarResponse>
  </soapenv:Body>
</soap:Envelope>
```

#### **Recuperador de valores referenciales de códigos de Tipos de comprobante (FEParamGetTiposCbte)** 

Este método permite consultar los tipos de comprobantes habilitados en este WS. 

##### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

```
https://wswhomo.afip.gov.ar/wsfev1/service.asmx?op=FEParamGetTiposCbte
```

##### **Mensaje de solicitud** 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0102-00.png)


```
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FEParamGetTiposCbte>
       <ar:Auth>
        <ar:Token>string</ar:Token>
        <ar:Sign>string</ar:Sign>
        <ar:Cuit>long</ar:Cuit>
      </ar:Auth>
    </ar:FEParamGetTiposCbte>
  </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



##### **Mensaje de respuesta** 

Retorna el  universo  de tipos de comprobante validos. 

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-
instance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap=”http://schemas.xmlsoap.org/soap/envelope/”>
  <soap:Body>
    <FEParamGetTiposCbteResponse
xmlns=”http://ar.gov.afip.dif.fev1/”>
      <FEParamGetTiposCbteResult>
        <ResultGet>
          <CbteTipo>
            <Id>int</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </CbteTipo>
          <CbteTipo>
            <Id>int</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </CbteTipo>
        </ResultGet>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0103-00.png)


```
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
      </FEParamGetTiposCbteResult>
    </FEParamGetTiposCbteResponse>
  </soap:Body>
</soap:Envelope>
```

##### Donde: 

##### **FEParamGetTiposCbteResult:** 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|Información de los diferentes tipos de comprobantes<br>permitidos.|N|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



**ResultGet:** Detalle de los tipos de comprobantes;  esta compuesto por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Int (3)|Código  de comprobante|S|
|Desc|String (250)|Descripción|S|
|FchDesde|String (8)|Fecha de vigencia desde|S|
|FchHasta|String (8)|Fecha de vigencia hasta|N|



#### **Recuperador de valores referenciales de códigos de Tipos de Conceptos (FEParamGetTiposConcepto)** 

Este método devuelve los tipos de conceptos posibles en este WS. 

##### **Dirección URL (Homologación)** 

Este servicio se llama desde: 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0104-00.png)


```
https://wswhomo.afip.gov.ar/wsfev1/service.asmx?op=
```

```
EparamGetTiposConcepto
```

##### **Mensaje de solicitud** 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FEParamGetTiposConcepto>
           <ar:Auth>
            <ar:Token>sring</ar:Token>
            <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
      </ar:FEParamGetTiposConcepto>
   </soapenv:Body>
</soapenv:Envelope>
```

donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



#### Mensaje de respuesta 

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-
instance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap=”http://schemas.xmlsoap.org/soap/envelope/”>
  <soap:Body>
    <FEParamGetTiposConceptoResponse
xmlns=”http://ar.gov.afip.dif.fev1/”>
      <FEParamGetTiposConceptoResult>
        <ResultGet>
          <ConceptoTipo>
            <Id>int</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </ConceptoTipo>
          <ConceptoTipo>
            <Id>int</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0105-00.png)


```
          </ConceptoTipo>
        </ResultGet>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
      </FEParamGetTiposConceptoResult>
    </FEParamGetTiposConceptoResponse>
  </soap:Body>
</soap:Envelope>
```

##### donde: 

##### **_FEParamGetTiposConceptoResult_** 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|Información de los diferentes tipos de conceptos permitidos.|N|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



**ResultGet:** Detalle de los tipos de conceptos;  esta compuesto por los siguientes campos: 

##### donde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Int (2)|Código  de concepto|S|
|Desc|String (250)|Descripción|S|
|FchDesde|String (8)|Fecha de vigencia desde|S|
|FchHasta|String (8)|Fecha de vigencia hasta|N|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0106-00.png)


#### **Recuperador de valores referenciales de códigos de Tipos de Documentos (FEParamGetTiposDoc)** 

Este método retorna el universo de tipos de documentos disponibles en el presente WS. 

##### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

```
https://wswhomo.afip.gov.ar/wsfev1/service.asmx?op=FEParamGetTiposDoc
```

##### **Mensaje de solicitud** 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FEParamGetTiposDoc>
         <ar:Auth>
              <ar:Token>string</ar:Token>
              <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
      </ar:FEParamGetTiposDoc>
   </soapenv:Body>
</soapenv:Envelope>
```

donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



#### Mensaje de respuesta 

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-
instance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap=”http://schemas.xmlsoap.org/soap/envelope/”>
  <soap:Body>
    <FEParamGetTiposDocResponse
xmlns=”http://ar.gov.afip.dif.fev1/”>
      <FEParamGetTiposDocResult>
        <ResultGet>
          <DocTipo>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0107-00.png)


```
            <Id>int</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </DocTipo>
          <DocTipo>
            <Id>int</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </DocTipo>
        </ResultGet>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
      </FEParamGetTiposDocResult>
    </FEParamGetTiposDocResponse>
  </soap:Body>
</soap:Envelope>
```

##### donde: 

FEParamGetTiposDocResult: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|Información sobre los tipos de documento aceptados.|N|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



##### **ResultGet:** 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Int (2)|Código  de tipo  de documento|S|
|Desc|String (250)|Descripción|S|
|FchDesde|String(8)|Fecha de vigencia desde|S|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0108-00.png)


|FchHasta|String (8)|Fecha de vigencia hasta<br>N|
|---|---|---|



#### **Recuperador de valores referenciales de códigos de Tipos de Alícuotas (FEParamGetTiposIva)** 

Mediante este método se obtiene la totalidad de alícuotas de IVA posibles de uso en el presente WS, detallando código y descripción. 

#### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

```
https://wswhomo.afip.gov.ar/wsfev1/service.asmx?op=FEParamGetTiposIva
```

##### **Mensaje de solicitud** 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FEParamGetTiposIva>
           <ar:Auth>
            <ar:Token>string</ar:Token>
            <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
      </ar:FEParamGetTiposIva>
   </soapenv:Body>
</soapenv:Envelope>
```

##### donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



#### Mensaje de respuesta 

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-
instance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap=”http://schemas.xmlsoap.org/soap/envelope/”>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0109-00.png)


```
  <soap:Body>
    <FEParamGetTiposIvaResponse
xmlns=”http://ar.gov.afip.dif.fev1/”>
      <FEParamGetTiposIvaResult>
        <ResultGet>
          <IvaTipo>
            <Id>string</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </IvaTipo>
          <IvaTipo>
            <Id>string</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </IvaTipo>
        </ResultGet>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
      </FEParamGetTiposIvaResult>
    </FEParamGetTiposIvaResponse>
  </soap:Body>
</soap:Envelope>
```

##### donde: 

##### **FEParamGetTiposIvaResult:** 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|Información sobre los tipos de alícuotas permitidas.<br>Contiene los datos IvaTipo|N|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



**IvaTipo** 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0110-00.png)


|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Int (2)|Tipo  de IVA|S|
|Desc|String (250)|Descripción|S|
|FchDesde|String (8)|Fecha de vigencia desde|S|
|FchHasta|String (8)|Fecha de vigencia hasta|N|



#### **Recuperador de valores referenciales de códigos de Tipos de Monedas (FEParamGetTiposMonedas)** 

Este método retorna el universo de Monedas disponibles en el presente WS, indicando id y descripción de cada una. 

##### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

```
https://wswhomo.afip.gov.ar/wsfev1/service.asmx?op=
FEParamGetTiposMonedas
```

##### **Mensaje de solicitud** 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FEParamGetTiposMonedas>
           <ar:Auth>
              <ar:Token>string</ar:Token>
              <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
      </ar:FEParamGetTiposMonedas>
   </soapenv:Body>
</soapenv:Envelope>
```

donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0111-00.png)


|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|



#### Mensaje de respuesta 

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-
instance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap=”http://schemas.xmlsoap.org/soap/envelope/”>
  <soap:Body>
    <FEParamGetTiposMonedasResponse
xmlns=”http://ar.gov.afip.dif.fev1/”>
      <FEParamGetTiposMonedasResult>
        <ResultGet>
          <Moneda>
            <Id>string</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </Moneda>
          <Moneda>
            <Id>string</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </Moneda>
        </ResultGet>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
      </FEParamGetTiposMonedasResult>
    </FEParamGetTiposMonedasResponse>
  </soap:Body>
</soap:Envelope>
```

donde: 

##### **FEParamGetTiposMonedasResult:** 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0112-00.png)


|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|Información de los tipos de monedas disponibles.|N|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



**ResultGet:** Detalle de los tipos de monedas;  esta compuesto por los siguientes cam- <u>pos:</u> 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|String (3)|Código  de moneda|S|
|Desc|String (250)|Descripción|S|
|FchDesde|String (8)|Fecha de vigencia desde|S|
|FchHasta|String (8)|Fecha de vigencia hasta|N|



#### **Recuperador de valores referenciales de códigos de Tipos de datos Opcionales (FEParamGetTiposOpcional)** 

Este método permite consultar los códigos y descripciones de los tipos de datos Opcionales que se encuentran habilitados para ser usados en el WS. 

##### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

`https://wswhomo.afip.gov.ar/wsfev1/service.asmx?op=` F `EParamGetTiposOpcional` 

##### **Mensaje de solicitud** 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FEParamGetTiposOpcional>
          <ar:Auth>
            <ar:Token>string</ar:Token>
            <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
      </ar:FEParamGetTiposOpcional>
   </soapenv:Body>
</soapenv:Envelope>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0113-00.png)


donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



#### Mensaje de respuesta 

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-
instance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap=”http://schemas.xmlsoap.org/soap/envelope/”>
  <soap:Body>
    <FEParamGetTiposOpcionalResponse
xmlns=”http://ar.gov.afip.dif.fev1/”>
      <FEParamGetTiposOpcionalResult>
        <ResultGet>
          <OpcionalTipo>
            <Id>string</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </OpcionalTipo>
          <OpcionalTipo>
            <Id>string</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </OpcionalTipo>
        </ResultGet>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0114-00.png)


```
          </Evt>
        </Events>
      </FEParamGetTiposOpcionalResult>
    </FEParamGetTiposOpcionalResponse>
  </soap:Body>
</soap:Envelope>
```

##### donde: **_FEParamGetTiposOpcionalResult:_** 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|Información de los tipos de datos opcionales|N|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



**ResultGet:** Detalle de los tipos de datos opcionales; esta compuesto por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|String (4)|Identificador de campo  opcional|S|
|Desc|String (250)|Descripción|S|
|FchDesde|String (8)|Fecha de vigencia desde|S|
|FchHasta|String (8)|Fecha de vigencia hasta|N|



#### **Recuperador de valores referenciales de códigos de Tipos de Tributos (FEParamGetTiposTributos)** 

Devuelve los posibles códigos de tributos que puede contener un comprobante y su descripción. 

##### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

```
https://wswhomo.afip.gov.ar/wsfev1/service.asmx?op=FEParamGetTiposTributos
```

##### **Mensaje de solicitud** 

Recibe las credenciales de autenticación y la cuit del usuario representado. 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0115-00.png)


```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FEParamGetTiposTributos>
          <ar:Auth>
            <ar:Token>string</ar:Token>
            <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
      </ar:FEParamGetTiposTributos>
   </soapenv:Body>
</soapenv:Envelope>
```

donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



#### Mensaje de respuesta 

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-
instance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap=”http://schemas.xmlsoap.org/soap/envelope/”>
  <soap:Body>
    <FEParamGetTiposTributosResponse
xmlns=”http://ar.gov.afip.dif.fev1/”>
      <FEParamGetTiposTributosResult>
        <ResultGet>
          <TributoTipo>
            <Id>short</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </TributoTipo>
          <TributoTipo>
            <Id>short</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </TributoTipo>
        </ResultGet>
        <Errors>
          <Err>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0116-00.png)


```
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
      </FEParamGetTiposTributosResult>
    </FEParamGetTiposTributosResponse>
  </soap:Body>
</soap:Envelope>
```

##### donde: 

##### **FEParamGetTiposTributosResult:** 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|Información de los tipos de tributos posibles.|N|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



**ResultGet:** Detalle de los tipos de tributos;  esta compuesto por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Int (2)|Código  de Tributo|S|
|Desc|String (250)|Descripción|S|
|FchDesde|String (8)|Fecha de vigencia desde|S|
|FchHasta|String (8)|Fecha de vigencia hasta|N|



#### **Recuperador de los puntos de venta asignados a Facturación Electrónica que soporten CAE y CAEA vía Web Services (FEParamGetPtosVenta)** 

Este método permite consultar los puntos de venta para ambos tipos de Código de Autorización (CAE y CAEA) gestionados previamente por la CUIT emisora. 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0117-00.png)


##### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

```
https://wswhomo.afip.gov.ar/wsfev1/service.asmx?op=FEParamGetPtosVenta
```

##### **Mensaje de solicitud** 

Recibe las credenciales de autenticación, cuit del usuario representado. 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FEParamGetPtosVenta>
        <ar:Auth>
           <ar:Token>string</ar:Token>
           <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
      </ar:FEParamGetPtosVenta>
   </soapenv:Body>
</soapenv:Envelope>
```

donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



#### Mensaje de respuesta 

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-
instance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap=”http://schemas.xmlsoap.org/soap/envelope/”>
  <soap:Body>
    <FEParamGetPtosVentaResponse
xmlns=”http://ar.gov.afip.dif.FEV1/”>
      <FEParamGetPtosVentaResult>
        <ResultGet>
          <PtoVenta>
<Nro>int</Nro>
            <EmisionTipo>string</EmisionTipo>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0118-00.png)


```
            <Bloqueado>string</Bloqueado>
            <FchBaja>string</FchBaja>
          </PtoVenta>
          <PtoVenta>
<Nro>int</Nro>
            <EmisionTipo>string</EmisionTipo>
            <Bloqueado>string</Bloqueado>
            <FchBaja>string</FchBaja>
          </PtoVenta>
        </ResultGet>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
      </FEParamGetPtosVentaResult>
    </FEParamGetPtosVentaResponse>
  </soap:Body>
</soap:Envelope>
```

##### donde: 

##### **_FEParamGetPtosVentaResult:_** 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|Información de los puntos de venta electrónicos habilitados<br>para CAE o CAEA.  Contiene el dato PtoVenta|N|
|PtoVenta|Información sobre los puntos de venta|S|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



PtoVenta: Detalle de los tipos puntos de venta electrónicos;  esta compuesto por los siguientes campos: 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0119-00.png)


|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Nro|Int (5)|Punto de venta|S|
|EmisionTipo|String (8)|Identifica si es punto de venta para CAE o<br>CAEA|S|
|Bloqueado|String (1)|Indica si el  punto  de venta esta bloqueado.<br>De darse esta situación se deberá ingresar al<br>ABM de puntos de venta a regularizar la<br>situación Valores S o N|S|
|FchBaja|String (8)|Indica la fecha de baja en caso  de estarlo|N|



#### **Recuperador de cotización de moneda (FEParamGetCotizacion)** 

Retorna la última cotización de la base de datos aduanera de la moneda ingresada. Este valor es orientativo. 

##### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

```
https://wswhomo.afip.gov.ar/wsfev1/service.asmx?op=
FEParamGetCotizacion
```

##### **Mensaje de solicitud** 

Recibe las credenciales de autenticación, cuit del usuario representado y  el código  de moneda. 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FEParamGetCotizacion>
          <ar:Auth>
           <ar:Token>string</ar:Token>
           <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
        <ar:MonId>string</ar:MonId>
        <!--Optional:-->
        <ar:FchCotiz>string</ar:FchCotiz>
      </ar:FEParamGetCotizacion>
   </soapenv:Body>
</soapenv:Envelope>
```

donde: 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0120-00.png)


|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|MonId|Código  de moneda de la que se solicita cotización.|S|
|FchCotiz|Fecha a la cual se consulta la cotización de la moneda<br>ingresada|N|



##### **Mensaje de respuesta** 

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-
instance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap=”http://schemas.xmlsoap.org/soap/envelope/”>
  <soap:Body>
    <FEParamGetCotizacionResponse
xmlns=”http://ar.gov.afip.dif.FEV1/”>
      <FEParamGetCotizacionResult>
        <ResultGet>
          <MonId>string</MonId>
          <MonCotiz>double</MonCotiz>
          <FchCotiz>string</FchCotiz>
        </ResultGet>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0121-00.png)


```
        </Events>
      </FEParamGetCotizacionResult>
    </FEParamGetCotizacionResponse>
  </soap:Body>
</soap:Envelope>
```

##### donde: **FEParamGetCotizacionResult:** 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|cotización de la moneda solicitada y fecha de la misma|S|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



##### **ResultGet:** 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|MonCotiz|Double (4+6)|Cotización de la moneda|N|
|MonId|String (3)|Código  de moneda|S|
|FchCotiz|String (8)|Fecha de la cotización.<br>Formato yyyymmdd|N|



#### **Validaciones y errores** 

##### **Validaciones que se aplican sobre el objeto <FEParamGetCotizacion>** 

##### **Validaciones Excluyentes** 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0122-00.png)


|**Campo/Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|MonId|12000|Campo <MonId> debe ser algunos de los habilitados en el presente<br>WS.  Para consultar los valores posible utilizar el método FEParamGe-<br>tTiposMonedas|
|MonId|12001|Campo <MonId> es obligatorio ingresarlo.|
|FchCotiz|12002|Campo FchCotiz No corresponde a una fecha valida con formato YYY-<br>YMMDD|



#### **Método  para informar CAEA sin movimiento (FECAEASinMovimientoInformar)** 

Esta operación permite informar a la administración cuales fueron los CAEA’s otorgados que no sufrieron movimiento alguno para un determinado punto de venta. El cliente envía el requerimiento, el cual es atendido por el WS, superadas las validaciones de seguridad se registrara la fecha por la cual se informo la falta de movimientos. 

##### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

`https://wswhomo.afip.gov.ar/wsfev1/service.asmx` <u>?op=</u> `FECAEASinMovimientoInformar` 

#### Mensaje de solicitud 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECAEASinMovimientoInformar>
        <ar:Auth>
          <ar:Token>string</ar:Token>
          <ar:Sign>string</ar:Sign>
           <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
         <ar:PtoVta>int</ar:PtoVta>
        <ar:CAEA>string</ar:CAEA>
      </ar:FECAEASinMovimientoInformar>
   </soapenv:Body>
</soapenv:Envelope>
```

donde: 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0123-00.png)


|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign y Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|PtoVta|Punto de Venta para el que no se utilizó el CAEA informado|S|
|CAEA|CAEA que se está informando como no utilizado para el<br>punto de venta indicado|S|



##### **Mensaje de respuesta** 

Retorna el resultado del proceso de informar un CAEA como no utilizado. 

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap12:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-
instance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap12=”http://www.w3.org/2003/05/soap-envelope”>
  <soap12:Body>
    <FECAEASinMovimientoResponse
xmlns=”http://ar.gov.afip.dif.FEV1/”>
      <FECAEASinMovimientoResult>
        <CAEA>string</CAEA>
        <FchProceso>string</FchProceso>
        <Resultado>string</Resultado>
        <PtoVta>int</PtoVta>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
      </FECAEASinMovimientoResult>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0124-00.png)


```
    </FECAEASinMovimientoResponse>
  </soapenv:Body>
</soapenv:Envelope>
```

donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
||Información completa del  CAEA sin movimientos. Contiene||
|FECAEASinMovimi<br>entoResult|los datos CAEA, FchProceso, Resultado, PtoVta, Errors y<br>Events.|S|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



**FECAEASinMovimientoResult:** El objeto resultante informante del resultado del proceso contiene los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|CAEA|String (14)|Código de Autorización electrónico<br>anticipado|S|
|FchProceso|String (8)|Fecha de Procesamiento del CAEA<br>informado como sin movimientos|N|
|Resultado|String (1)|Aprobado o Rechazado|N|
|PtoVta|Int (5)|Punto de venta vinculado al CAEA<br>informado.|S|



#### **Validaciones y errores** 

Controles aplicados: 

|**Campo /**<br>**Grupo**|**Código de**<br>**Error**|**Validación**|
|---|---|---|
|<CAEA>|1200|El código de CAEA que se está informando debe ser del tipo de código<br>de autorización CAEA|
|<CUIT>|1201|Corresponda a la CUIT del Emisor indicada en <Auth><Cuit>|
|<CAEA>/|1202|Que el CAEA/PtoVta no esté informado como utilizado en algún|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0125-00.png)


|<PtoVta>||comprobante|
|---|---|---|
|Fecha de<br>envío de la<br>solicitud|1203|La fecha de envío de la solicitud debe ser mayor a la fecha de inicio de<br>vigencia del CAEA que se está informando.|
|<PtoVta>|1204|El PtoVta debe corresponder a un punto de venta habilitado para el<br>régimen CAEA|
|<PtoVta>|1205|El punto de venta deberá haber estado activo durante la vigencia del<br>CAEA|
|<PtoVta>|1206|El punto de venta deberá haber estar comprendido  entre 1 y 99998|
|<CAEA>|1207|CAEA y formato válido|
|PtoVta|1209|El punto de venta informado como sin movimiento ya fue notificado|



#### **Método Dummy para verificación de funcionamiento de infraestructura (FEDummy)** 

#### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

```
https://wswhomo.afip.gov.ar/wsfev1/service.asmx?op=FEDummy
```

#### **Mensaje de solicitud** 

El método no posee parámetros de ingreso 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FEDummy/>
   </soapenv:Body>
</soapenv:Envelope>
```

#### **Mensaje de respuesta** 

Retorna  la comprobación vía “ping” de los elementos principales de infraestructura del servicio. 

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-
instance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap=”http://schemas.xmlsoap.org/soap/envelope/”>
  <soap:Body>
    <FEDummyResponse xmlns=”http://ar.gov.afip.dif.FEV1/”>
      <FEDummyResult>
        <AppServer>string</AppServer>
        <DbServer>string</DbServer>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0126-00.png)


`<AuthServer>` **`string`** `</AuthServer>` <mark>`</FEDummyResult> </FEDummyResponse>`</mark> `</soap:Body>` </soap:Envelope> 

donde: 

||**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|---|
|AppServer||String (2)|Servidor de aplicaciones|S|
|DbServer||String (2)|Servidor de base de datos|S|
|AuthServer||String (2)|Servidor de autenticación|S|



#### **Recuperador de ultimo valor de comprobante registrado (FECompUltimoAutorizado)** 

Retorna el ultimo comprobante autorizado para el tipo de comprobante / cuit / punto de venta ingresado / Tipo de Emisión 

#### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

```
https://wswhomo.afip.gov.ar/wsfev1/service.asmx?
op=FECompUltimoAutorizado
```

#### **Mensaje de solicitud** 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECompUltimoAutorizado>
         <ar:Auth>
          <ar:Token>string</ar:Token>
          <ar:Sign>string</ar:Sign>
          <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
         <ar:PtoVta>int</ar:PtoVta>
         <ar:CbteTipo>int</ar:CbteTipo>
      </ar:FECompUltimoAutorizado>
   </soapenv:Body>
</soapenv:Envelope>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0127-00.png)


donde: 

##### **FECompUltimoAutorizado:** 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign y Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



|**Campo**||**Detalle**|**Obligatorio**|
|---|---|---|---|
|PtoVta|Punto  de venta||S|
|CbteTipo|Tipo de comprobante||S|



#### **Mensaje de respuesta** 

Retorna el  último número de comprobante registrado para el punto de venta y tipo de comprobante enviado. 

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-
instance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap=”http://schemas.xmlsoap.org/soap/envelope/”>
  <soap:Body>
    <FECompUltimoAutorizadoResponse
xmlns=”http://ar.gov.afip.dif.FEV1/”>
      <FECompUltimoAutorizadoResult>
        <PtoVta>int</PtoVta>
        <CbteTipo>int</CbteTipo>
        <CbteNro>int</CbteNro>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0128-00.png)


```
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
      </FECompUltimoAutorizadoResult>
    </FECompUltimoAutorizadoResponse>
  </soap:Body>
</soap:Envelope>
```

donde: 

##### **FECompUltimoAutorizadoResult** : 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|FECompUltimoAut<br>orizadoResul|Información completa del  CAEA sin movimientos. Contiene<br>PtoVta, CbteTipo, CbteNro, Errors y Events|S|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|PtoVta|Int (5)|Punto  de venta|S|
|CbteTipo|Int (3)|Tipo de comprobante|S|
|CbteNro|Long (8)|Número de comprobante|N|



#### **Validaciones, acciones y errores** 

Controles aplicados: 

|**Campo /**<br>**Grupo**|**Código de**<br>**Error**|**Validación**|
|---|---|---|
|<PtoVta>|11000|El PtoVta debe ser válido comprendido entre 1 y 99998|
|<CbteTipo>|11001|Debe de ser algunos de los habilitados en este WS. Consultar método<br>FEParamGetTiposCbte|
|<PtoVta>|11002|Debe ser un punto de venta habilitado en este WS. Consultar método<br>FEParamGetPtosVenta|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0129-00.png)


#### **Recuperador de cantidad máxima de registros FECAESolicitar / FECAEARegInformativo (FECompTotXRequest)** 

Retorna la cantidad máxima de registros que se podrá incluir en un request al  método FECAESolicitar / FECAEARegInformativo. 

#### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

```
https://wswhomo.afip.gov.ar/wsfev1/service.asmx?op=FECompTotXRequest
```

#### **Mensaje de solicitud** 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECompTotXRequest>
           <ar:Auth>
            <ar:Token>string</ar:Token>
            <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
      </ar:FECompTotXRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign y Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



#### **Mensaje de respuesta** 

```
<?xml version=”1.0” encoding=”utf-8”?>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0130-00.png)


```
<soap:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-
instance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap=”http://schemas.xmlsoap.org/soap/envelope/”>
  <soap:Body>
   <FECompTotXRequestResponse xmlns=”http://ar.gov.afip.dif.FEV1/”>
      <FECompTotXRequestResult>
        <RegXReq>int</RegXReq>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
      </FECompTotXRequestResult>
    </FECompTotXRequestResponse>
  </soap:Body>
</soap:Envelope>
```

##### Dónde: **FECompTotXRequestResult:** 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|FECompTotXRequ<br>estResult|Contiene los datos RegXReq, Errors y Events.|S|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|||Cantidad máxima de registros que se pueden||
|RegXReq|Int (4)|incluir en un Request de solicitud de CAE e<br>Informar CAEA.|S|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0131-00.png)


#### **Método para informar comprobantes emitidos con  CAEA (FECAEARegInformativo)** 

Este método permite informar para cada CAEA otorgado, la totalidad de los comprobantes emitidos y asociados a cada CAEA. Por cada comprobante se enviará una solicitud, la cual será procesada por el WS pudiendo producirse alguna de las siguientes situaciones: 

- Supere todas las validaciones, la solicitud es aprobada. 

- No supere alguna de las validaciones excluyentes, la solicitud será rechazada. 

- No supere alguna de las validaciones no excluyentes, la solicitud es aprobada con observaciones. 

#### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

```
https://wswhomo.afip.gov.ar/wsfev1/service.asmx?
op=FECAEARegInformativo
```

#### **Mensaje de solicitud** 

Recibe la información del comprobante o lote de comprobantes. 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECAEARegInformativo>
         <ar:Auth>
            <ar:Token>string</ar:Token>
            <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
         <ar:FeCAEARegInfReq>
            <ar:FeCabReq>
               <ar:CantReg>int</ar:CantReg>
               <ar:PtoVta>int</ar:PtoVta>
               <ar:CbteTipo>int</ar:CbteTipo>
            </ar:FeCabReq>
            <ar:FeDetReq>
               <ar:FECAEADetRequest>
                  <ar:Concepto>int</ar:Concepto>
                  <ar:DocTipo>int</ar:DocTipo>
                  <ar:DocNro>long</ar:DocNro>
                  <ar:CbteDesde>long</ar:CbteDesde>
                  <ar:CbteHasta>long</ar:CbteHasta>
                  <ar:CbteFch>string</ar:CbteFch>
                  <ar:ImpTotal>double</ar:ImpTotal>
                  <ar:ImpTotConc>double</ar:ImpTotConc>
                  <ar:ImpNeto>double</ar:ImpNeto>
                  <ar:ImpOpEx>double</ar:ImpOpEx>
                  <ar:ImpIVA>double</ar:ImpIVA>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0132-00.png)


```
                  <ar:ImpTrib>double</ar:ImpTrib>
                  <ar:FchServDesde>string</ar:FchServDesde>
                  <ar:FchServHasta>string</ar:FchServHasta>
                  <ar:FchVtoPago>string</ar:FchVtoPago>
                  <ar:MonId>string</ar:MonId>
                  <ar:MonCotiz>double</ar:MonCotiz>
                  <ar:CanMisMonExt>string</ar:CanMisMonExt>
                  <ar:CondicionIVAReceptorId>int</ar:CondicionIVA-
ReceptorId>
                  <ar:CbtesAsoc>
                     <ar:CbteAsoc>
                        <ar:Tipo>short</ar:Tipo>
                        <ar:PtoVta>int</ar:PtoVta>
                        <ar:Nro>long</ar:Nro>
                        <ar:Cuit>String</ar:Cuit>
                        <ar:CbteFch>String</ar:CbteFch>
                     </ar:CbteAsoc>
                  </ar:CbtesAsoc>
                  <ar:Tributos>
                     <ar:Tributo>
                        <ar:Id>short</ar:Id>
                        <ar:Desc>string</ar:Desc>
                        <ar:BaseImp>double</ar:BaseImp>
                        <ar:Alic>double</ar:Alic>
                        <ar:Importe>double</ar:Importe>
                     </ar:Tributo>
                  </ar:Tributos>
                  <ar:Iva>
                     <ar:AlicIva>
                        <ar:Id>short</ar:Id>
                        <ar:BaseImp>double</ar:BaseImp>
                        <ar:Importe>double</ar:Importe>
                     </ar:AlicIva>
                  </ar:Iva>
                  <ar:Opcionales>
                     <ar:Opcional>
                        <ar:Id>string</ar:Id>
                        <ar:Valor>string</ar:Valor>
                     </ar:Opcional>
                  </ar:Opcionales>
                  <ar:PeriodoAsoc>
                     <ar:FchDesde>string</ar:FchDesde>
                     <ar:FchHasta>string</ar:FchHasta>
                  </ar:PeriodoAsoc>
                  <ar:CAEA>string</ar:CAEA>
                  <ar:CbteFchHsGen>string</ar:CbteFchHsGen>
                  <ar:Actividades>
                     <ar:Actividad>
                        <ar:Id>Long</ar:Id>
                     </ar:Actividad>
                  </ar:Actividades>
              </ar:FECAEADetRequest>
            </ar:FeDetReq>
         </ar:FeCAEARegInfReq>
      </ar:FECAEARegInformativo>
   </soapenv:Body>
</soapenv:Envelope>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0133-00.png)


Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign y Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|FeCAEARegInfReq|Información del comprobante o lote de comprobantes de<br>ingreso. Contiene los datos de FeCabReq y FeDetReq|S|
|FeCabReq|Información de la cabecera del comprobante o lote de<br>comprobantes de ingreso|S|
|FeDetReq /<br>FECAEADetRequest|Información del detalle del comprobante o lote de<br>comprobantes de ingreso.|S|



**FeCabReq** : La cabecera del comprobante o lote de comprobantes de ingreso está compuesta por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|CantReg|Int (4)|Cantidad de registros del detalle del comprobante o<br>lote de comprobantes de ingreso|S|
|CbteTipo|Int (3)|Tipo de comprobante que se está informando.  Si se<br>informa más de un comprobante, todos deben ser del<br>mismo tipo.|S|
|PtoVta|Int (5)|Punto de Venta del comprobante que se está<br>informando. Si se informa más de un comprobante,<br>todos deben corresponder al mismo punto de venta.|S|



**FeDetReq** : El detalle del comprobante o lote de comprobantes de ingreso esta compuesto por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|||Concepto del comprobante. Valores<br>permitidos||
|Concepto|Int (2)|1 Productos|S|
|||2 Servicios||
|||3 Productos y Servicios||
|DocTipo|Int (2)|Código de documento identificatorio del|S|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0134-00.png)


|**Campo**|**Tipo**|**Detalle**<br>comprador|**Obligatorio**|
|---|---|---|---|
|DocNro|Long (11)|Nro.  De identificación del comprador|S|
|CbteDesde|Long (8)|Nro. De comprobante desde<br>Rango 1- 99999999|S|
|CbteHasta|Long (8)|Nro. De comprobante registrado hasta<br>Rango 1- 99999999|S|
|CbteFch|String (8)|Fecha del comprobante (yyyymmdd). Para<br>Concepto igual a 1, la fecha de emisión del<br>comprobante puede ser hasta más 5 días<br>respecto de la fecha de generación. La misma<br>no podrá exceder el mes de presentación.Si se<br>indica Concepto igual a 2 ó 3 puede ser hasta<br>10 días anteriores o posteriores a la fecha de<br>generación|N|
|ImpTotal|Double<br>(13+2)|Importe  total  del  comprobante, Debe ser<br>igual a Importe neto no gravado + Importe<br>exento + Importe neto gravado + todos los<br>campos de IVA  al XX% + Importe de tributos|S|
|ImpTotConc|Double<br>(13+2)|Importe neto no gravado.<br>Debe ser menor o igual a Importe total y no<br>puede ser menor a cero.|S|
|ImpNeto|Double<br>(13+2)|Importe neto  gravado. Debe ser menor o igual<br>a Importe total y no puede ser menor a cero.|S|
|ImpOpEx|Double<br>(13+2)|Importe exento. Debe ser menor o igual a<br>Importe total y no puede ser menor a cero.|S|
|ImpIVA|Double<br>(13+2)|Suma de los importes del  array de IVA|S|
|ImpTrib|Double<br>(13+2)|Suma de los importes del  array de tributos|S|
|FchServDesde|String (8)|Fecha de inicio  del abono para el  servicio a<br>facturar. Dato  obligatorio  para concepto  2 o<br>3 (Servicios / Productos y Servicios). Formato<br>yyyymmdd|N|
|FchServHasta|String (8)|Fecha de fin del abono para el  servicio a<br>facturar. Dato  obligatorio  para concepto  2 o<br>3 (Servicios / Productos y Servicios). Formato<br>yyyymmdd. FchServHasta no puede ser menor<br>a FchServDesde|N|
|FchVtoPago|String (8)|Fecha de vencimiento  del  pago servicio a<br>facturar. Dato  obligatoriopara concepto  2 o|N|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0135-00.png)


|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|||3 (Servicios / Productos y Servicios). Formato<br>yyyymmdd. Debe ser igual o posterior a la<br>fecha del comprobante.||
|MonId|String (3)|Código  de moneda del  comprobante.<br>Consultar método  FEParamGetMonedas para<br>valores posibles|S|
|MonCotiz|Double<br>(4+6)|Cotización de la moneda informada. Para PES,<br>pesos  argentinos  la misma debe ser 1. De<br>informar el campo, el mismo no puede quedar<br>vacío.|N|
|CanMisMonExt|String (1)|Marca que identifica si el comprobante se<br>cancela en misma moneda del comprobante<br>(moneda extranjera). Valores posibles S o N.|N|
|||Condición Frente al IVA del receptor. Consultar<br>método “FEParamGetCondicionIvaReceptor”||
|CondicionIVARec<br>eptorId|Int (2)|Campo obligatorio. Si el valor informado no es<br>valido, para CAE rechazará y en CAEA<br>observará. Si el valor no existe rechazará en<br>ambos casos.|N|
|CbtesAsoc|Array|Array para informar los comprobantes<br>asociados <CbteAsoc>|N|
|Tributos|Array|Array para informar los tributos asociados a un<br>comprobante <Tributo>.|N|
|IVA|Array|Array para informar las alícuotas y sus<br>importes asociados a un comprobante.|N|
|Opcionales|Array|Array  de campos  auxiliares. Reservado  usos<br>futuros. Adicionales por R.G.|N|
|PeriodoAsoc|Periodo|Estructura compuesta por la fecha desde y la<br>fecha hasta del periodo que se quiere<br>identificar|N|
|CAEA|String (14)|Código de Autorización electrónico anticipado|S|
|CbteFchHsGen|String(14)|Fecha y Hora de generación del comprobante<br>por**_contingencia_**. Formato yyyymmddhhmiss|N|
|Actividades|Actividad|Array para informar las actividades asociadas a<br>un comprobante.|N|



**CbteAsoc** : Detalle de los comprobantes relacionados con el comprobante que se está informando (array). 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Tipo|Int(3)|Código  de tipo de comprobante. Consultar|S|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0136-00.png)


|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|||método  FEParamGetTiposCbte||
|PtoVta|Int (5)|Punto  de venta|S|
|Nro|Long (8)|Numero de comprobante|S|
|Cuit|Long (11)|Cuit Emisor del comprobante|N|
|CbteFch|String(8)|Fecha del comprobante asociado . Formato<br>yyyymmdd|N|



**Tributos** : Detalle de tributos relacionados con el  comprobante que se está informando 

<u>(array).</u> 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Int|Código  tributo según método<br>FEParamGetTiposTributos|S|
|Desc|String (80)|Descripción del  tributo.|N|
|BaseImp|Double (13+2)|Base imponible para la determinación del<br>tributo.|S|
|Alic|Double (3+2)|Alícuota|S|
|Importe|Double (13+2)|Importe del  tributo|S|



**IVA:** Detalle de alícuotas relacionadas con el comprobante que se está informando <u>(array).</u> 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Int (2)|Código  de tipo de iva. Consultar método<br>FEParamGetTiposIva|S|
|BaseImp|Double (13+2)|Base imponible para la determinación de la<br>alícuota.|S|
|Importe|Double (13+2)|Importe|S|



**Opcionales:** Campos auxiliares (array). Adicionales por R.G. 

Los datos opcionales sólo deberán ser incluidos si el emisor pertenece al conjunto de emisores habilitados a informar opcionales. En ese caso podrá incluir el o los datos opcionales que correspondan, especificando el identificador de dato opcional de acuerdo a la situación del emisor. El listado de tipos de datos opcionales se puede consultar con el método FEParamGetTiposOpcional. 

Ejemplo: si el emisor está incluido en el “Régimen de Promoción Industrial”, deberá incluir un array de opcionales con un registro como el sig 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0137-00.png)


<ar:Opcionales> 

<ar:Opcional> 

<ar:Id>2</ar:Id> <ar:Valor>12345678</ar:Valor> 

</ar:Opcional> 

</ar:Opcionales> 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|String(4)|Código  de Opcional, consultar método|S|
|||FEParamGetTiposOpcional||
|Valor|String (250)|Valor|S|



**Periodo** : Estructura que permite soportar un rango de fechas. 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|FchDesde|String(8)|Fecha correspondiente al inicio del perio-<br>do de los comprobantes que se quiere<br>identiricar|S|
|FchHasta|String(8)|Fecha correspondiente al fin del periodo<br>de los comprobantes que se quiere iden-<br>tificar|S|



**Actividad** : Detalle de la actividad relacionada con las actividades (array) que se indican en el comprobante a autorizar. 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Long (6)|Código  actividad según método<br>FEParamGetActividades|S|



#### **Mensaje de respuesta** 

Retorna la información del comprobante o lote de comprobantes de ingreso. Ante cualquier anomalía se retorna un array errores detectados (Errors) o un array de observaciones según corresponda. 

```
<soap:Envelope xmlns:soap=”http://www.w3.org/2003/05/soap-envelope”
xmlns:ar=”http://ar.gov.afip.dif.fev1/”>
   <soap:Header/>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0138-00.png)


```
   <soap:Body>
      <FECAEARegInformativoResponse>
         <FECAEARegInformativoResult>
            <FeCabResp>
               <Cuit>long</Cuit>
               <PtoVta>int</PtoVta>
               <CbteTipo>int</CbteTipo>
               <FchProceso>string</FchProceso>
               <CantReg>int</CantReg>
               <Resultado>string</Resultado>
            </FeCabResp>
            <FeDetResp>
               <FECAEADetResponse>
                  <Concepto>int</Concepto>
                  <DocTipo>int</DocTipo>
                  <DocNro>long</DocNro>
                  <CbteDesde>long</CbteDesde>
                  <CbteHasta>long</CbteHasta>
                  <Resultado>string</Resultado>
                  <CAEA>string</CAEA>
                  <CbteFch>string</CbteFch>
                  <Obs>
                     <Observaciones>
                        <Code>int</Code>
                        <Msg>string</Msg>
                     </Observaciones>
                  </Obs>
               </FECAEADetResponse>
            </FeDetResp>
            <Events>
               <Evt>
                  <Code>int</Code>
                  <Msg>string</Msg>
               </Evt>
            </Events>
            <Errors>
               <Err>
                  <Code>int</Code>
                  <Msg>string</Msg>
               </Err>
            </Errors>
         </FECAEARegInformativoResult>
      </FECAEARegInformativoResponse>
   </soap:Body>
</soap:Envelope>
```

Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|FECAEARegInformativo<br>Result|Información del comprobante o lote de comprobantes de<br>ingreso,|S|
||Información de la cabecera del comprobante o lote de||
|FeCabResp|comprobantes enviada en el request + atributos<br>adicionales como resultado y fecha de proceso.|S|
|FeDetResp /|Información del detalle del comprobante o lote de|S|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0139-00.png)


||comprobantes de ingreso + atributos adicionales como<br>ser:||
|---|---|---|
|FECAEADetResponse|resultado del procesamiento.||
||Fecha del comprobante.||
||Observaciones sobre el comprobante.||
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



**FeCabResp** : La cabecera del comprobante o lote de comprobantes de ingreso estará compuesta por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Cuit|Long (11)|Cuit del contribuyente|S|
|PtoVta|Int (5)|Punto  de venta|S|
|CbteTipo|Int (3)|Tipo  de comprobante|S|
|FchProceso|String (14)|Fecha de proceso  formato  yyyymmddhhmiss|S|
|CantReg|Int (4)|Cantidad de registros del detalle del comprobante<br>o lote de comprobantes de ingreso|S|
|Resultado|String (1)|Resultado|S|



**FeDetResp:** El detalle del comprobante o lote de comprobantes de ingreso estará compuesto por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Concepto|Int (2)|Concepto|S|
|DocTipo|Int (2)|Código de documento identificatorio del<br>comprador|S|
|DocNro|Long (11)|Nro.  De identificación del comprador|S|
|CbteDesde|Long (8)|Nro. De comprobante desde|S|
|CbteHasta|Long (8)|Nro. De comprobante registrado hasta|S|
|CbteFch|String (8)|Fecha del comprobante|N|
|Resultado|String (1)|Resultado|S|
|CAEA|String (14)|Código de Autorización electrónico anticipado|N|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0140-00.png)


|**Campo**<br>Observaciones|**Tipo**<br>Array|**Detalle**<br>Detalle de observaciones, del comprobante|**Obligatorio**<br>N|
|---|---|---|---|



**Observaciones** : La estructura de datos Obs muestra el  detalle de observaciones para un comprobante determinado;   estará compuesta por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Code|Int (5)|Código  de observación|S|
|Msg|String (255)|Mensaje|S|



#### **Validaciones y errores** 

##### **Controles aplicados al objeto < Auth>** Validaciones Excluyentes 

|**Campo /**<br>**Grupo**|**Código de**<br>**error**|**Descripción de la validación**|
|---|---|---|
|<Auth><Cuit>|10000|La CUIT del emisor debe estar registrada y activa en las bases de la<br>Administración.|



##### **Controles aplicados al objeto <FeCabReq>** Validaciones Excluyentes 

|**Campo /**<br>**Grupo**|**Código de**<br>**error**|**Descripción de la validación**|
|---|---|---|
|<CantReg>|10001|Cantidad de registros de detalle del comprobante o lote de comprobantes<br>de ingreso <CantReg> debe estar comprendido entre 1 y 9998|
|<CantReg>|10002|La cantidad de registros del detalle del comprobante o lote de<br>comprobantes de ingreso debe ser igual a lo informado en cabecera del<br>comprobante o lote de comprobantes de ingreso <CantReg>.|
|Cantidad de<br>registros<br>incluidos|10003|La cantidad de registros en detalle debe ser menor igual al valor permitido.<br>Consulte método FECompTotXRequest para obtener cantidad máxima de<br>registros por cada requerimiento. Para comprobantes del tipo MiPyMEs<br>(FCE), la cantidad habilitada es 1 comprobante por request|
|CbteTipo|700|Obligatorio.  Valores permitidos:|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0141-00.png)


|**Campo /**<br>**Grupo**|**Código de**<br>**error**|**Descripción de la validación**|
|---|---|---|
|||1: Factura A<br>2: Nota de Débito A<br>3: Nota de Crédito A<br>4: Recibo A<br>6: Factura B<br>7: Nota de Débito B<br>8: Nota de Crédito B<br>9: Recibo B<br>11: Factura C<br>12: Nota de Débito C<br>13: Nota de Crédito C<br>15: Recibo C<br>51: Factura “A con leyenda operación sujeta a retención”_(CAEA observa_<br>_comprobante)_<br>52: Nota de Débito “A con leyenda operación sujeta a retención”_(CAEA_<br>_observa comprobante)_<br>53: Nota de Crédito “A con leyenda operación sujeta a retención”_(CAEA_<br>_observa comprobante)_<br>54: Recibo “A con leyenda operación sujeta a retención”<br>63: Liquidaciones A<br>64: Liquidaciones B<br>201: Factura de Crédito electrónica MiPyMEs (FCE) A<br>202: Nota de Débito electrónica MiPyMEs (FCE) A<br>203: Nota de Crédito electrónica MiPyMEs (FCE) A<br>206: Factura de Crédito electrónica MiPyMEs (FCE) B<br>207: Nota de Débito electrónica MiPyMEs (FCE) B<br>208: Nota de Crédito electrónica MiPyMEs (FCE) B<br>211: Factura de Crédito electrónica MiPyMEs (FCE) C<br>212: Nota de Débito electrónica MiPyMEs (FCE) C<br>213: Nota de Crédito electrónica MiPyMEs (FCE) C<br>Consultar método_FEParamGetTiposCbte_|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0142-00.png)


|**Campo /**<br>**Grupo**|**Código de**<br>**error**|**Descripción de la validación**|
|---|---|---|
|PtoVta|1300|Campo PtoVta debe estar comprendido entre 1 y 99998.|
|||El punto de Venta debe ser del tipo habilitado para CAEA - Fact. Elect.<br>(RECE) - RI IVA / CAEA – Fact. Elect. (RECE) -  Contingencias / CAEA – Fact.<br>i|
|PtoVta|701|Elect. (RECE) - Exento en IVA - Contingencias / CAEA – Fact. Elect. (RECE) -<br>Monotributo - Contingencias y no debe estar bloqueado a la fecha en que<br>se emitió el comprobante. Consultar método  FEParamGetPtosVenta.|



##### **Verificaciones que se realizan sobre el elemento < FECAEADetRequest>** 

##### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|
|---|---|---|
|CbteFch|702|Debe estar comprendida dentro de la fecha desde<br>y fecha hasta de vigencia del CAEA|
|CbteDesde / CbteHasta / PtoVta /<br>CbteTipo|703|El número de comprobante informado debe ser<br>mayor en 1 al último informado para igual punto<br>de venta y tipo de comprobante. Consultar<br>método FECompUltimoAutorizado|
|CbteFch /PtoVta / CbteTipo|704|La fecha del comprobante debe ser mayor o igual<br>a la fecha del último comprobante informado para<br>igual tipo de comprobante y punto de venta.|
|CAEA|705|Debe corresponder a la CUIT que está informando|
|Fecha de envío de la solicitud|1414|Al informar un comprobante con la modalidad<br>CAEA, la fecha en la que se informa el<br>comprobante debe ser mayor a la fecha de<br>entrada en vigencia del CAEA vinculado|
|CAEA / PtoVta|709|La fecha de alta del  punto  de venta deberá ser<br>menor o  igual a la fecha de vigencia “hasta” del<br>CAEA|
|MonId|1401|El campo MonId es obligatorio  y debe<br>corresponder a algún valor devueltopor  el|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0143-00.png)


|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|
|---|---|---|
|||método FEParamGetTiposMonedas.|
|Concepto|713|Valores permitidos:<br>1 Productos<br>2 Servicios<br>3 Productos y Servicios<br>Consultar método FEParamGetTiposConcepto|
|ImpIVA / Iva / AlicIva|715|Si ImpIVA es igual a 0 los objetos Iva y AlicIva solo<br>deben informarse con ImpIVA = 3 (iva 0)<br>Si ImpIVA es mayor a 0 el objeto Iva y AlicIva son<br>obligatorios.<br>El objeto AlicIva es obligatorio y no debe ser nulo<br>si ingresa Iva.|
|<ImpTotConc>|717|El campo ImpTotConc (Importe neto no gravado)<br>no puede ser menor a cero (0).<br>El campo ImpTotConc soporta 13 números para la<br>parte entera y 2 para los decimales.|
|<ImpOpEx>|718|El campo ImpOpEx soporta 13 números para la<br>parte entera y 2 para los decimales.<br>El campo ImpOpEx (importe exento) no puede ser<br>menor a cero (0).|
|<ImpNeto>|719|El campo ImpNeto (Importe neto  gravado) no<br>puede ser menor a cero (0)<br>El campo ImpNeto soporta 13 números para la<br>parte entera y 2 para los decimales.|
|<ImpTrib>|723|El campo ImpTrib (Importe de tributos) no puede<br>ser menor a cero (0).<br>El campo ImpTrib soporta 13 números para la<br>parte entera y 2 para los decimales.|
|<ImpIVA>|1407|El campo ImpIVA (Importe de IVA) no puede ser<br>menor a cero (0).<br>El campo ImpIVA soporta 13 números para la<br>parte entera y 2 para los decimales.|
|<MonCotiz>|726|El campo MonCotiz es obligatorio y mayor a 0<br>Debe ser igual a 1 (uno) si <MonId> es igual a PES.<br>Si <MonId> es diferente a PES que <MonCotiz> sea<br>Mayor a 0.|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0144-00.png)


|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|
|---|---|---|
|||El campo MonCotiz es opcional  si  informa el<br>campo CanMisMonExt con el valor S y el tipo de<br>comprobante es factura y la moneda tiene<br>cotización en Banco Nación.<br>El campo MonCotiz soporta 4 números para la<br>parte entera y 6 para los decimales.|
|CAEA|780|Deberá corresponder a un CAEA registrado en las<br>bases de la Administración|
|PtoVta / CbteFch|781|La fecha de alta del punto  de venta deberá ser<br>menor o igual a la fecha del comprobante|
|CAEA|782|Obligatorio, numérico de 14 posiciones|
|CbteFch|783|Obligatorio, formato_yyyymmdd_|
|CbteDesde / CbteHasta|784|Obligatorio, entero; valores comprendidos entre 1<br>y 99999999.|
|<CbteHasta> / <CbteDesde>|1416|Para comprobantes tipo B, <CbteHasta> sea mayor<br>o igual a <CbteDesde>|
|<CbteTipo> / <CbteDesde> /<br><CbteHasta>|1415|Para comprobantes tipo  B (CbteDesde distinto a<br>CbteHasta) y el resultado de la operación ImpTotal<br>/ (CbteHasta – CbteDesde + 1 ) < monto en pesos<br>resultante según RG4444, el campo  DocNro<br>deberá ser cero (0) y el campo 144DocTipo 99.|
|DocTipo / DocNro / CbteDesde /<br>CbteHasta|1417|Para comprobantes B o C (CbteDesde igual a<br>CbteHasta) mayor o igual a monto en pesos<br>resultante según RG4444, DocTipo debe ser uno<br>de los valores devueltos por el método<br>FEParamGetTiposDoc distinto a 99 y DocNro<br>deberá ser mayor a 0.|
|DocTipo / DocNro / CbteDesde /<br>CbteHasta|1418|Para comprobantes B o C (CbteDesde igual a<br>CbteHasta) menor a monto en pesos resultante<br>según RG4444, si DocTipo = 99 DocNro debe ser<br>igual a 0.|
|DocTipo / DocNro / CbteDesde /<br>CbteHasta|1419|Para comprobantes B o C (CbteDesde igual a<br>CbteHasta) menor a monto en pesos resultante<br>según RG4444, si DocTipo es distinto a 99, DocNro<br>debe ser mayor a 0.|
|<CbteTipo> / <CbteDesde> /<br><CbteHasta>|1422|Para comprobantes tipo B, <CbteDesde> distinto a<br><CbteHasta> el resultado de la operación<br>ImpTotal / (CbteHasta – CbteDesde + 1 ) < monto<br>en pesos resultante según RG4444.|
|<CbteTipo> / <CbteDesde> /|711|Para comprobantes clase A y comprobantes|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0145-00.png)


|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|
|---|---|---|
|<CbteHasta>||MiPyMEs (FCE) el campo CbteDesde debe ser igual<br>al campo CbteHasta|
|<CbteTipo> / <DocTipo>|1403|Para comprobantes clase A el campo  DocTipo<br>debe ser igual a 80 (CUIT)|
|<ImpTotal>|1409|El campo ImpTotal no puede ser menor a cero (0).<br>El campo ImpTotal soporta 13 números para la<br>parte entera y 2 para los decimales.|
|<DocTipo> / <DocNro>|1404|Para comprobantes tipo B o tipo C, si informa<br><DocTipo> y <DocNro>, <DocTipo> debe ser un<br>valor devuelto por el método<br>FEParamGetTiposDoc.|
|<CbteTipo> / <DocNro>|1405|Para comprobantes tipo B o tipo C el campo<br>DocNro debe ser un valor comprendido entre 0 y<br>99999999999|
|<CbteTipo> / <DocNro>|1421|Para comprobantes tipo A el campo  DocNro debe<br>ser un valor comprendido entre 20000000000 y<br>60000000000|
|DocTipo / DocNro|788|Cuando se informa tipo de comprobante 80, el<br>documento informado no puede ser el mismo al<br>ingresado en el campo <Auth><Cuit>|
|||Si ImpTrib es igual a 0 el objeto Tributos y Tributo<br>no deben informarse.|
|<ImpTrib> / <Tributos> /<br><Tributo>|1423|Si ImpTrib es mayor a 0 el objeto Tributos y<br>Tributo son obligatorios.<br>Si ImpTrib mayor a 0, Tributos y Tributo no pueden<br>venir vacíos.|
|<Opcionales><CbteTipo>|1426|El array <Opcionales> no es obligatorio. Solo<br>puede informarse si <CbteTipo> es 1, 2, 3, 4, 5, 6,<br>7, 8, 34, 39, 60, 63, 64, 201, 202, 203, 206, 207,<br>208, 211, 212, 213|
|<Compradores>|1432|No se encuentra habilitado informar compradores<br>en el régimen de información para la modalidad<br>CAEA.|
|<CbteTipo>/<br><CbteDesde>/|1433|Para comprobantes tipo C <CbteHasta> debe ser<br>igual a <CbteDesde>.|
|<CbteHasta>|||
|<CbteTipo>/<br><ImpTotConc>|1434|Para comprobantes tipo C, el campo “Importe<br>neto no gravado”  <ImpTotConc> debe ser igual a|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0146-00.png)


|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|
|---|---|---|
|||cero (0).|
|<CbteTipo>/<br><ImpOpEx>|1435|Para comprobantes tipo C, el campo <ImpOpEx><br>debe ser igual a cero (0).|
|<CbteTipo>/<br><ImpNeto>|1436|Para comprobantes tipo C el campo <ImpNeto><br>corresponde al Importe del Sub Total.|
|<CbteTipo>/<br><ImpTrib>|1437|Para comprobantes tipo C, el campo “Importe de<br>tributos”  <ImpTrib>. No puede ser menor a cero<br>(0).|
|<CbteTipo>/<br><ImpIVA>|1438|Para comprobantes tipo C, el campo “Importe de<br>IVA” < ImpIVA> debe ser igual a cero (0).|
|<CbteTipo>/<br><ImpTotal>/<br><ImpNeto> /<br><ImpTrib> /|1439|Para comprobantes tipo C, el campo  “Importe<br>Total” <ImpTotal>, debe ser igual  a la  suma de<br>ImpNeto + ImpTrib.<br>Margen de error:<br>Error relativo porcentual deberá ser <= 0.01% o el<br>error absoluto <=0.01|
|<CbteFchHsGen>|1440|Si el punto de venta es para CONTINGENCIAS<br>CAEA el campo es obligatorio informarlo|
|<CbteFchHsGen>|1441|Si informa el campo, el mismo tiene que contener<br>un valor según lo definido en la estructura.<br>Formato yyyymmddhhmiss|
|<Iva>|1443|Si el tipo de comprobante es C, el array de IVA no<br>debe informarse.|
|<PtoVta> /<CbteTipo>|1444|Si el comprobante es tipo “A”, “B”, “A con leyenda<br>operación sujeta a retención” los puntos de venta<br>habilitados son CAEA - Fact. Elect. (RECE) - RI IVA /<br>CAEA - Fact. Elect. (RECE) - RI IVA - Contingencias.<br>Si el comprobante es tipo C, los puntos de venta<br>habilitados son CAEA - Fact. Elect. (RECE) - Exento<br>en IVA – Contingencias /<br>CAEA - Fact. Elect. (RECE) - Monotributo -<br>Contingencias|
|<FeCabReq><CbteTipo> /<br><CbteTipo> / <DocNro>|1445|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), el campo DocNro para<br>comprobantes deberá ser un valor registrado en el<br>padrón de arca, en condición activa.|
|<CbteTipo>/<DocNro>|1446|Si el tipo de comprobanteque está autorizando es|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0147-00.png)


|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|
|---|---|---|
|||MiPyMEs (FCE), el campo DocNro para<br>comprobantes deberá ser un valor registrado en el<br>padrón de arca, en condición activa.|
|<FeCabReq><CbteTipo>/<br><FECAEDetRequest><CbtesAsoc>|1450|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE) y corresponde a un comprobante<br>de débito o crédito, es obligatorio informar<br>comprobantes asociados.|
|<FeCabReq><CbteTipo>/<br><CbteAsoc><Tipo><PtoVta><Nro<br>><Cuit>|1451|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE) y corresponde a un comprobante<br>de débito o crédito. Tener en cuenta que:<br>- sí el comprobante asociado  se encuentra<br>rechazado por el comprador hay que informar el<br>código de anulación correspondiente sobre el<br>campo "Adicionales por RG",  códigos 22  -<br>Anulación. Valor “S”<br>- sí el comprobante asociado  no se encuentra<br>rechazado por el comprador hay que informar el<br>código de no anulación correspondiente sobre el<br>campo "Adicionales por RG",  códigos 22  -<br>Anulación. Valor “N”|
|<Auth><Cuit><br><FeCabReq><CbteTipo>/<br><CbteAsoc><Cuit>|1452|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), el CUIT del emisor del<br>comprobante asociado debe coincidir con el CUIT<br>del emisor del comprobante a autorizar.|
|<FeCabReq><CbteTipo>/<br><CbteAsoc><Tipo>|1453|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), Débito o Crédito sin código de<br>Anulación siempre debe asociar 1 solo<br>comprobante tipo factura.|
|<FeCabReq><CbteTipo>/<br><CbteAsoc><Tipo>|1454|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), Débito o Crédito sin código de<br>Anulación solo puede asociar:<br>Para comprobantes A, asociar 201 o  (91, 88, 988,<br>990, 991, 993, 994, 995, 996, 997).<br>Para comprobantes B, asociar 206 o  (91, 88, 988,<br>990, 991, 993, 994, 995, 996, 997).<br>Para comprobantes C, asociar 211 o  (91, 88, 988,<br>990, 991, 993, 994, 995, 996, 997).|
|<FeCabReq><CbteTipo>/<br><CbteAsoc> / <Tipo> / <PtoVta> /|1455|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), Débito o Crédito, es obligatorio<br>informar la fecha del comprobante asociado|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0148-00.png)


|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|
|---|---|---|
|<Nro> / <Cuit> / <CbteFch>|||
|<FeCabReq><CbteTipo>/<br><FeDetReq>/<CbteFch>/<br><CbteAsoc> / <Tipo> / <PtoVta> /<br><Nro> / <Cuit> / <CbteFch>|1456|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), Débito o Crédito, la fecha del<br>comprobante asociado tiene que ser igual o<br>menor a la fecha del comprobante que se está<br>autorizando|
|<FeCabReq><CbteTipo>/<br><CbteAsoc> / <Tipo> / <PtoVta> /<br><Nro> / <Cuit> / <CbteFch>|1457|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), Débito o Crédito, el comprobante<br>debe existir autorizado en las bases de esta<br>Administración con la misma fecha informada en<br>el asociado.|
|<FeCabReq><CbteTipo>/<br><FECAEDetRequest><DocTipo><<br>DocNro>|1458|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), el receptor del comprobante debe<br>tener habilitado el domicilio fiscal electrónico|
|<FeCabReq><CbteTipo>/<br><Opcionales>|1459|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE)<br>es obligatorio informar <Opcionales>|
|<FeCabReq><CbteTipo>/<br><FchVtoPago>|1460|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), Tipo 201 - FACTURA DE CREDITO<br>ELECTRONICA MiPyMEs (FCE) A / 206 - FACTURA<br>DE CREDITO ELECTRONICA MiPyMEs (FCE) B / 211<br>- FACTURA DE CREDITO ELECTRONICA MiPyMEs<br>(FCE)C,es obligatorio informar FchVtoPago|
|<FeCabReq><CbteTipo>/<br><FchVtoPago> /<br><FECAEDetRequest><CbteFch>|1461|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), la fecha de vencimiento de pago<br>(FchVtoPago) debe ser posterior o igual a la fecha<br>de emisión (CbteFch) o fecha de presentación (fe-<br>cha actual),laque seaposterior|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|1462|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), informa opcionales, el valor co-<br>rrecto para el código 2101 es un CBU numérico de<br>22 caracteres.|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|1463|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), informa opcionales, el valor co-<br>rrecto para el código 2102 es un ALIAS alfanuméri-<br>co de 6 a 20 caracteres.|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|1464|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), informa opcionales, el valor co-<br>rrecto para el código 22 es “S” o “N”:<br>S = Es de Anulación<br>N = No es de Anulación|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0149-00.png)


|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|
|---|---|---|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|1465|Si el tipo de comprobante que está autorizando es<br>Factura (201, 206, 211) del tipo MiPyMEs (FCE), in-<br>forma opcionales,es obligatorio informar CBU.|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|1466|Si el tipo de comprobante que está autorizando<br>NO es MiPyMEs (FCE), no informar los códigos<br>2101,2102,22,27|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|1467|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), es obligatorio informar al menos<br>uno de los sig. códigos 2101,22,27|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|1468|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), Factura (201, 206, 211), no infor-<br>mar Código de Anulación|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|1469|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), Debito (202, 207, 212) o Crédito<br>(203,208,213)No informar CBUyALIAS.|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|1470|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), Debito (202, 207, 212) o Crédito<br>(203,208,213)informar Código de Anulación|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|1471|Si el tipo de comprobante que está autorizando es<br>factura MiPyMEs (FCE), el CBU debe estar registra-<br>do en las bases de esta administración, vigente y<br>pertenecer al emisor del comprobante.|
|<FeCabReq><CbteTipo>/<br><FchVtoPago>|1472|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), el campo “fecha de vencimiento<br>para el pago”  <FchVtoPago>  no debe informarse<br>si NO es Factura de Crédito. En el caso de ser<br>Débito o Crédito, solo puede informarse si es de<br>Anulación.|
|||Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE) del tipo A, el receptor del<br>comprobante informado en DocTipo y  DocNro<br>debe corresponder a un contribuyente activo en el<br>Impuesto al Valor Agregado o Responsable<br>Monotributo.|
|<FeCabReq><CbteTipo>/<br><CbteTipo> / <DocNro>|1474|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE) del tipo B, el receptor del<br>comprobante informado en DocTipo y  DocNro<br>debe corresponder a un contribuyente activo en el<br>Impuesto Iva, Monotributo o Exento.<br>Si el tipo de comprobante que esta autorizando es<br>MiPyMEs (FCE) del tipo C, el receptor del<br>comprobante informado en DocTipo y  DocNro<br>debe corresponder a un contribuyente activo en el<br>Impuesto Iva, Monotributo o Exento.|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0150-00.png)


|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|
|---|---|---|
|<FeCabReq><CbteTipo>/<br><CbteTipo> / <DocNro>|1475|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE) no se permite informar DocNro<br>23000000000 (No Categorizado)|
|<FeCabReq><CbteTipo>/<br><CbteTipo> / <DocNro>|1476|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), el receptor del comprobante<br>informado en DocTipo y  DocNro debe<br>corresponder a un contribuyente caracterizado<br>como GRANDE o que opto por PYME. Su activida<br>principal debe corresponderse con alguna de las<br>alcanzadas por el régimen.|
|<FeCabReq><CbteTipo>/<br><MonId><br><CbteAsoc>|1477|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), débito o crédito, el mismo debe<br>tener la misma moneda que el comprobante aso-<br>ciado o Pesos para ajuste en las diferencias de<br>cambio (post aceptación/rechazo)|
|<FeCabReq><CbteTipo>/<br><FECAEDetRequest><DocTipo><<br>DocNro>/<br><CbteAsoc>|1478|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), es débito o crédito, deben<br>coincidir emisores y receptores.<br>Si el comprobante ES de anulación, para autorizar<br>un débito, el tipo de comprobante a asociar debe<br>ser crédito y para autorizar un crédito, el tipo de<br>comprobante a asociar debe ser una factura o un<br>débito.|
|<FeCabReq><CbteTipo>/<br><MonId><br><CbteAsoc>/<br><FeCabReq><ImpTotal>|1479|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), es crédito el monto del<br>comprobante a autorizar no puede ser mayor o<br>igual al saldo actual de la cuenta corriente. Ver<br>micrositio factura de crédito|
|<FeCabReq><CbteTipo>/<br><CbteAsoc>/|1480|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), es crédito o débito A, de<br>anulación, solo se encuentra habilitado asociar un<br>comprobante de crédito A. Utilizar debito para<br>anular crédito o utilizar crédito para anular débito<br>o factura.|
|<FeCabReq><CbteTipo>/<br><CbteAsoc>/|1481|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), es crédito o débito B, de<br>anulación, solo se encuentra habilitado asociar un<br>comprobante de crédito B. Utilizar debito para<br>anular crédito o utilizar crédito para anular débito<br>o factura.|
|<FeCabReq><CbteTipo>/|1482|Puede identificar una o varias Referencias<br>Comerciales según corresponda. Informar bajo el|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0151-00.png)


|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|
|---|---|---|
|<Opcionales><Id><Valor>||código 23. Campo alfanumérico de 50 caracteres<br>como máximo.|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|1483|Si informa opcionales con más de un identificador<br>23 – Referencia Comercial, no repetir el valor.|
|<FeCabReq><CbteTipo>/<br><CbteAsoc>/|1486|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), es crédito o débito C, de<br>anulación, solo se encuentra habilitado asociar un<br>comprobante de crédito C. Utilizar debito para<br>anular crédito o utilizar crédito para anular débito<br>o factura.|
|<CbteTipo> / <DocTipo> /<br><DocNro>|1487|Para comprobantes MiPyMEs (FCE) el documento<br>del receptor debe ser 80 CUIT.|
|<FeCabReq><CbteTipo>/<br><CbteAsoc> / <Tipo> / <PtoVta> /<br><Nro> / <Cuit> / <CbteFch>|1488|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), Débito o Crédito, el comprobante<br>debe existir autorizado en las bases de esta<br>Administración.|
|<FeCabReq><CbteTipo>/<br><FECAEADetRequest><PeriodoAs<br>oc>|1490|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), no se encuentra habilitado<br>informar PeriodoAsoc.|
|<FeCabReq><CbteTipo>/<br><FECAEADetRequest><CbtesAsoc<br>>/<br><FECAEADetRequest><PeriodoAs<br>oc>|1491|Si el comprobante es Debito o Crédito, se deberá<br>informar de forma obligatoria los campos Fecha<br>Comprobantes Asociados Desde/Hasta, o al menos<br>un comprobante asociado.|
|<FeCabReq><CbteTipo>/<br><FECAEADetRequest><PeriodoAs<br>oc>|1492|Si el comprobante es Factura no se deberá<br>informar los campos Fecha Comprobantes<br>Asociados Desde/Hasta|
|<FECAEADetRequest><PeriodoAs<br>oc><FchDesde>|1493|Si envía estructura PeriodoAsoc es obligatorio<br>enviar FchDesde.|
|<FECAEADetRequest><PeriodoAs<br>oc><FchHasta>|1494|Si envía estructura PeriodoAsoc es obligatorio<br>enviar FchHasta.|
|<FECAEADetRequest><PeriodoAs<br>oc><FchDesde>|1495|El campo PeriodoAsoc.FchDesde debe<br>corresponder a una fecha valida con formato<br>YYYYMMDD|
|<FECAEADetRequest><PeriodoAs<br>oc><FchHasta>|1496|El campo PeriodoAsoc.FchHasta debe<br>corresponder a una fecha valida con formato<br>YYYYMMDD|
|<FECAEADetRequest><PeriodoAs|1497|Las fechas informadas en PeriodoAsoc deben ser|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0152-00.png)


|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|
|---|---|---|
|oc><FchDesde>/<br><FECAEADetRequest><PeriodoAs<br>oc><FchHasta>||superiores a 01/01/2006|
|<FECAEADetRequest><PeriodoAs<br>oc><FchDesde>/<br><FECAEADetRequest><PeriodoAs<br>oc><FchHasta>|1498|Las fechas informadas en PeriodoAsoc , FchHasta<br>debe ser superior o igual a FchDesde.|
|<FECAEADetRequest><PeriodoAs<br>oc><FchHasta>|1499|Las fecha informada en PeriodoAsoc.FchHasta<br>debe ser anterior o igual a la fecha de emisión del<br>comprobante que estamos autorizando|
|<FECAEADetRequest<br>><CbtesAsoc><CbteFch>|1502|Informar de forma obligatoria la fecha de Emisión<br>del comprobante asociado si el punto de venta del<br>comprobante asociado es Controlador Fiscal o<br>FactuWeb y el tipo de Comprobante asociado es<br>Factura, Recibo, Nota de Débito/Nota de Crédito|
|<FECAEADetRequest<br>><CbtesAsoc><CbteFch>|1503|De informar fecha de Emisión del comprobante<br>asociado y el punto de venta es Controlador Fiscal<br>o FactuWeb, la fecha no puede ser posterior al día<br>de hoy.|
|<FECAEADetRequest><CbtesAsoc<br>><CbteFch>|1504|Si se informan deben tener el siguiente formato<br>yyyymmdd.|
|<FECAEADetRequest>/<br><Opcionales><Id>/<CbteTipo>|1505|Si el comprobante es del tipo A (1, 2, 3, 4, 5, 34,<br>39, 60, 63) e intenta informar datos opcionales<br>según Resolución General 3668, los valores<br>posibles para los identificadores son 5, 61, 62, 7.|
|<FECAEADetRequest>/<br><Opcionales><Id>/<br><Opcionales><Valor>|1506|Si informa Id = 5, el valor ingresado no puede ser<br>blanco y debe ser alfanumérico de 2 caracteres.|
|<FECAEADetRequest>/<br><Opcionales><Id>/<br><Opcionales><Valor>|1507|Si informa Id = 5, el contenido del campo <Valor><br>debe corresponder a un código de EXCEPCION<br>válido comprendido por alguno de los sig:<br>01 – Locador / Prestador del mismo<br>02 – Congresos / Eventos<br>03 – Operación contemplada en RG 74<br>04 – Bienes de Cambio<br>05 – Ropa de trabajo<br>06 – Intermediario|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0153-00.png)


|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|
|---|---|---|
|<FECAEADetRequest>/<br><Opcionales><Id>/<br><Opcionales><Valor>|1508|Si informa Id = 61, el valor ingresado no puede ser<br>blanco y debe ser numérico de 2 caracteres.|
|<FECAEADetRequest>/<br><Opcionales><Id>/<br><Opcionales><Valor>|1509|Si informa Id = 61, el contenido del campo <Valor><br>debe corresponder a un código que represente el<br>tipo de documento del firmante. Ver método<br>FEParamGetTiposDoc.|
|<FECAEADetRequest>/<br><Opcionales><Id>/<br><Opcionales><Valor>|1510|Si informa Id = 62, el valor ingresado no puede ser<br>blanco y debe ser numérico de 11 caracteres como<br>máximo.|
|<FECAEADetRequest>/<br><Opcionales><Id>/<br><Opcionales><Valor>|1511|Si informa Id = 7, el valor ingresado no puede ser<br>blanco y debe ser numérico de 2 caracteres.|
|<FECAEADetRequest>/<br><Opcionales><Id>/<br><Opcionales><Valor>|1512|Si informa Id = 7, el contenido del campo <Valor><br>debe corresponder a un código de carácter<br>firmante válido comprendido por alguno de los sig:<br>01 – Titular<br>02 – Director / Presidente<br>03 – Apoderado<br>04 – Empleado|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|1513|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), informa opcionales, el tipo de<br>dato correcto para el código 27 es un<br>alfanumérico de 3 caracteres.|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|1514|Si el tipo de comprobante que está autorizando es<br>MiPyMEs (FCE), informa opcionales y el código es<br>27, los valores posibles son:<br>SCA = "TRANSFERENCIA AL SISTEMA DE<br>CIRCULACION ABIERTA"<br>ADC = "AGENTE DE DEPOSITO COLECTIVO"|
|<FeCabReq><CbteTipo>/<br><Opcionales><Id><Valor>|1515|Si el tipo de comprobante que está autorizando es<br>Factura del tipo MiPyMEs (201, 206, 211),  es<br>obligatorio informar <Opcionales> con id = 27. Los<br>valores posibles son SCA o ADC.|
|<FECAEADetRequest>/|1517|Si el comprobante es del tipo B e intenta informar<br>datos opcionales según Resolución General 4004-|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0154-00.png)


|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|
|---|---|---|
|<Opcionales><Id>||E, los valores posibles para los identificadores son<br>17, 1801, 1802.|
|<FECAEADetRequest>/<br><Opcionales><Id><Valor>|1518|Si informa id = 17 (RG 4004-E Locación de<br>inmuebles destino "casa-habitación"), el valor<br>ingresado no puede ser blanco y debe ser un<br>numérico de 1 carácter:<br>1 (uno) = facturación a través de intermediario<br>2 (dos) = facturación directa|
|<FECAEADetRequest>/<br><Opcionales><Id><Valor>|1519|Si informa Id = 1801 (RG 4004-E Locación de<br>inmuebles destino "casa-habitación") con un CUIT<br>propietario/locador no repetirlo dentro de la lista<br>de propietarios/locadores|
|<FECAEADetRequest>/<br><Opcionales><Id><Valor>|1520|Si informa Id = 1802 (RG 4004-E Locación de<br>inmuebles destino "casa-habitación") el valor<br>ingresadono puede ser un blanco y debe ser un<br>alfanumérico de 100 caracteres como máximo que<br>representa el Nombre y Apellido<br>propietario/locador.|
|<FECAEADetRequest>/<br><Opcionales><Id><Valor>|1521|Si informa id 17 con valor 1 (Intermediario) (RG<br>4004-E Locación de inmuebles destino<br>"casahabitación"), deben informarse<br>obligatoriamente los identificadores 1801 y 1802.<br>Si informa id 17 con valor 2 (Directo) (RG 4004-E<br>Locación de inmuebles destino "casa-habitación"),<br>pueden no informarse los identificadores 1801,<br>1802. Solo informarlos cuando hay otro/s<br>propietarios/locadores|
|<FECAEADetRequest>/<br><Opcionales><Id><Valor>|1522|Si informa id = 1801 (RG 4004-E Locación de<br>inmuebles destino "casa-habitación"), el valor<br>ingresado no puede ser blanco y debe<br>corresponder al CUIT del propietario/locador.<br>Numérico de 11 caracteres.|
|<FECAEADetRequest>/<br><Opcionales><Id><Valor>|1523|Si informa Id = 1801 (RG 4004-E Locación de<br>inmuebles destino "casa-habitación"), verificar<br>que el número consignado se encuentra en los<br>padrones de ARCA.|
|<FECAEADetRequest>/<br><Opcionales><Id><Valor>|1524|Si informa Id = 1801 (RG 4004-E Locación de<br>inmuebles destino "casa-habitación") con un CUIT<br>propietario/locador no puede ser el mismo que el<br>emisor del comprobante.|
|<FECAEADetRequest>/|1525|Si informa id 1801 y id 1802 (RG 4004-E Locación<br>de inmuebles destino "casa-habitación"),la|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0155-00.png)


|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|
|---|---|---|
|<Opcionales><Id><Valor>||cantidad de opcionales con id 1801 y 1802 deben<br>ser iguales.|
|<FECAEADetRequest>/<br><Opcionales><Id><Valor>|1526|Si informa id 1801 y id 1802 (RG 4004-E Locación<br>de inmuebles destino "casa-habitación"), es<br>obligatorio informar el id 17 con valor 1<br>(Intermediario) o 2 (Directo)|
|<FECAEADetRequest> /<br><CanMisMonExt>|820|Si informa el campo CanMisMonExt, los valores<br>posibles son S o N y no debe quedar vacío.|
|<FECAEADetRequest> /<br><CondicionIVAReceptorId>|823|El campo de identificación de la Condición de IVA<br>del receptor no es un valor permitido. Para mayor<br>detalle consular el método<br>FEParamGetCondicionIvaReceptor.|
|<FECAEADetRequest> /<br><CondicionIVAReceptorId>|826|Campo Condición Frente al IVA del receptor es<br>obligatorio conforme a lo reglamentado por la<br>Resolución General N° 5616. Para mas información<br>consular método<br>FEParamGetCondicionIvaReceptor.|
|<CbteTipo> / <DocTipo> /<br><DocNro>|1528|El número de documento receptor informado no<br>corresponde al Tipo de Documento receptor<br>indicado (CUIT)|



##### **Validaciones NO Excluyentes** 

|**Campo**|**Código de**<br>**Observ.**|**Validación**|
|---|---|---|
|<CbteTipo> / <DocNro>|708|El campo DocNro para comprobantes Tipo A<br>deberá ser un valor registrado y ACTIVO en el<br>padrón de arca.|
|<ImpTotConc> / <ImpOpEx> /<br><ImpNeto> / <ImpTrib> /|724|El campo  “Importe Total” <ImpTotal>, debe ser<br>igual  a la  suma de ImpTotConc + ImpNeto +<br>ImpOpEx + ImpTrib + ImpIVA|
|<ImpIVA> / <ImpTotal>||Margen de error:|
|||Error relativoporcentual deberá ser <= 0.01% o el|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0156-00.png)


|**Campo**|**Código de**<br>**Observ.**|**Validación**|
|---|---|---|
|||error absoluto <=0.01|
|FchServHasta|728|Debe informarse solo si <Concepto> es igual a 2 ó<br>3. En otro caso no corresponde.|
|||Debe ser igual a la sumatoria de la totalidad de los<br>campos <importe> (dentro de <AlicIVA>)|
|<ImpIVA>|725|Margen de error:<br>Error relativo porcentual deberá ser <= 0.01% o el<br>error absoluto <=0.01 * cantidad de alícuotas de<br>IVA  ingresadas*|
|<CbteTipo> / <DocTipo> /<br><DocNro>|1402|Para comprobantes Tipo A deberá encontrarse<br>registrado en condición activa en el Impuesto al<br>Valor Agregado o Responsable Monotributo.|
|<FchServDesde>|727|FchServDesde debe informarse solo si Concepto es<br>igual a 2 o 3. En otro caso no corresponde.|
|<CbteTipo> / <DocTipo> /<br><DocNro>|1420|Para comprobantes tipo B o C (CbteDesde igual a<br>CbteHasta) y DocTipo 80, 86, 87, DocNro deberá<br>ser un valor registrado en el padrón de arca. Si<br>DocTipo es 80 y DocNro es 23000000000 (No<br>Categorizado) esta validación no se tendrá en<br>cuenta.|
|||La suma de los campos <BaseImp> en  <AlicIva><br>debe  ser igual al valor ingresado  en  ImpNeto.<br>Esta validación no deberá ser tenida en cuenta,<br>cuando el <CbteTipo> sea 02, 03, 07, 08.|
|<ImpNeto> / <AlicIva> <BaseImp>|1408|Margen de error:<br>Error relativo porcentual deberá ser <= 0.01% o el<br>error absoluto <=0.01 * cantidad de alícuotas de<br>IVA ingresadas *|
|FchVtoPago|1411|Debe ser mayor o igual a la fecha del comprobante.|
|FchVtoPago|729|Debe informarse solo si <Concepto> es igual a 2 ó<br>3. En otro caso no corresponde.|
|<FchServDesde>/ <FchServHasta>|1412|<FchServDesde> no puede ser posterior al campo<br><FchServHasta>.|
|<ImpTrib>|1406|Debe ser igual a la sumatoria de la totalidad de los<br>campos <Importe> (dentro de <Tributos>).<br>Margen de error:|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0157-00.png)


|**Campo**|**Código de**<br>**Observ.**|**Validación**|
|---|---|---|
|||Error relativo porcentual deberá ser <= 0.01% o el<br>error absoluto <=0.01 * cantidad de tributos*|
|CAEA /  <PtoVta>|1424|El CAEA y punto de venta no debe estar informado<br>sin movimientos.|
|<ImpTrib> <DocTipo><DocNro>|1425|Falta informar en la sección Otros Tributos el<br>tributo con ID = 13 – Percepción de IVA No<br>Categorizado según la RG 2126/2006.<br>Si <CbteTipo> es igual a 6, 7 u 8, <DocTipo> es 80<br>(CUIT), <DocNro> es 23000000000 (No<br>Categorizado), la suma de ImpNeto + ImpIVA es<br>mayor a 0 (cero), y el campo ImpTrib = 0, debe<br>informar el ID “13 – Percepción de IVA No<br>Categorizado“ en el array de tributos con un<br>importe mayor a 0 (cero)|
|<FchServDesde>/<br><FchServHasta>/ <FchVtoPago>|1413|Si se informan deben tener el siguiente formato<br>yyyymmdd.|
|<ImpNeto>/<br><Iva>.<AlicIva>|1427|Si ImpNeto es mayor a 0, el objeto AlicIva es<br>obligatorio y no debe ser nulo.|
|<Auth><Cuit> /<br><CbteTipo> /<br><CbteFch>|1429|No se encuentra habilitado a emitir comprobantes<br>“A” a la fecha de emisión del comprobante. El<br>comprobante  queda observado.|
|<Auth><Cuit> /<br><CbteTipo> /<br><CbteFch>|1431|Al momento de emitir el comprobante, debe estar<br>dado de alta en el Impuesto.|
|<CbteFchHsGen>|1442|Si el punto de venta informado no es para<br>CONTINGENCIA no informar el campo<br><CbteFchHsGen>|
|<CbteFch>/<br><CbteFchHsGen>/<br><Concepto>|1445|El campo <CbteFch> podrá estar  comprendido  en<br>el  rango  N-5 y N+5 siendo  N la fecha<br>CbteFchHsGen (contingencia) para Concepto= 01<br>Productos.<br>-  Para Concepto 02, 03 el  campo CbteFch debe<br>estar  comprendido  en el  rango  N-10 y N+10<br>siendo N la fecha CbteFchHsGen (contingencia).|
|<Auth><Cuit>/<br><FeCabReq><CbteTipo>/<br><FECAEDetRequest><DocNro>/|1485|Según la categorización de las CUITs emisora y<br>receptora y el monto facturado debe realizar una<br>factura  de crédito electrónica MiPyMEs (FCE). Ver<br>micrositio.|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0158-00.png)


|**Campo**|**Código de**<br>**Observ.**|**Validación**|
|---|---|---|
|<FECAEDetRequest><ImpTotal> /<br><FECAEDetRequest><MonCotiz><br>/ Tope|||
|<DocTipo>/<br><DocNro>/|1489|Si el tipo de documento del receptor del<br>comprobante que está autorizando es CUIT (código<br>Tipo de Documento 80) y la CUIT se encuentra<br>inactiva por haber sido incluida en la consulta de<br>facturas apócrifas, no podrá computarse el crédito<br>fiscal.|
|<FECAEADetRequest><Tributos><<br>Id>/<br><FECAEADetRequest><PeriodoAs<br>oc><FchDesde>/<br><FECAEADetRequest><PeriodoAs<br>oc><FchHasta>|1500|Si en la estructura Tributos informa percepciones,<br>PeriodoAsoc.FchDesde y PeriodoAsoc.FchHasta<br>deben corresponder al mismo Mes/Anio|
|<FECAEADetRequest><CbteFch>/<br><FECAEADetRequest><CbtesAsoc<br>><CbteFch>|1501|Si el comprobante asociado se autorizó de forma<br>electrónica y tiene una fecha de emisión posterior<br>a la fecha de emisión del comprobante por el cual<br>se está solicitando la autorización, ambos deberán<br>ser del mismo mes/año.|
|<CbteTipo> / <DocNro>|1516|Para comprobantes Clase “A” y “A con leyenda<br>operación sujeta a retención”, donde el receptor<br>del comprobante informado en <DocTipo> y<br><DocNro> se encuentra activo en el Impuesto<br>Responsable Monotributo, “El crédito fiscal<br>discriminado en el presente comprobante solo<br>podrá ser computado a efectos del Procedimiento<br>permanente de transición al Régimen General.”|
|<CbteTipo> / <DocNro>|814|Para comprobantes Clase “A” y “A con leyenda<br>operación sujeta a retención”, se ha detectado que<br>esta pendiente de presentación el formulario de<br>habilitación de comprobantes o su fecha de<br>presentación es anterior a la fecha de alta en IVA.<br>Para el caso que el comprobante no sea una Nota<br>de Crédito, se debe proceder a anular la operación<br>clase “A” y “A con leyenda operación sujeta a<br>retención” emitida, mediante una Nota de Crédito.|
|<CbteTipo> / <DocNro> /<br><FECAEADetRequest><CbteFch>/|815|A la fecha de emisión del comprobante, no te<br>encontrabas habilitado a la emisión de<br>comprobantes clase “A” / “A con leyenda<br>operación sujeta a retención”. Tenés que proceder<br>a emitir la Nota de Crédito,o anular la operación,|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0159-00.png)


|**Campo**|**Código de**<br>**Observ.**|**Validación**|
|---|---|---|
|||según corresponda.|
|<CbteTipo> / <DocNro> /<br><FECAEADetRequest> / ImpTotal|816|El monto total del comprobante emitido, excede el<br>límite establecido para la categoría máxima de<br>Monotributo. Por tal motivo, quedarías excluido<br>automáticamente teniendo que solicitar el alta de<br>los tributos (impositivos y de los recursos de la<br>seguridad social) en el régimen general de acuerdo<br>con tu actividad.|
|<CbteTipo> / <DocNro> /<br><FECAEADetRequest> / ImpTotal|817|El monto del comprobante emitido, excede el<br>límite establecido para su categoría de<br>Monotributo. Tenelo en cuenta para la próxima<br>recategorización.|
|<FECAEADetRequest> /<br>ImpTotal / <CbteAsoc>|818|El importe de la nota de crédito supera el monto<br>del comprobante asociado que estás ajustando.<br>Verificá los montos ingresados y de tratarse de un<br>error, tenés que efectuar el ajuste o anulación de<br>la operación según corresponda.|
|<FECAEADetRequest> / <DocNro>|819|La CUIT receptora ingresada no existe.|
|<FECAEADetRequest> /<br><CanMisMonExt>|821|Si informa el campo MonCotiz, el mismo no podrá<br>superar en 1 a la cotizacion oficial. Ver Método<br>FEParamGetCotizacion.|
|<FECAEADetRequest> /<br><CanMisMonExt>|822|Si informa MonId = PES, el campo CanMisMonExt<br>no debe informarse o informarse con el valor N.|
|<FECAEADetRequest> /<br><CondicionIVAReceptorId>|824|El campo de identificación de Condición de IVA del<br>receptor no es valido para la clase de comprobante<br>informado. Para mas detalle consultar el Método:<br>FEParamGetCondicionIvaReceptor|
|<FECAEADetRequest> /<br><CondicionIVAReceptorId>|825|El campo Condición Frente al IVA del receptor<br>resultará obligatorio conforme lo reglamentado<br>por la Resolución General N° 5616. Para mas<br>información consular método<br>FEParamGetCondicionIvaReceptor.|
|<FECAEADetRequest> / <DocNro>|827|La CUIT receptora informada está inactiva o es<br>inválida. Se bebe emitir una Nota de Crédito o<br>anular la operación, según corresponda.|
|<FECAEADetRequest> / <DocNro>|828|La CUIT receptora se encuentra limitada por haber<br>sido caracterizada como sujeto no confiable en<br>materia de Seguridad Social.  Se bebe emitir una<br>Nota de Crédito o anular la operación, según<br>corresponda.|
|<FECAEADetRequest> / <DocNro>|829|El número de documento informado para el sujeto|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0160-00.png)


|**Campo**|**Código de**<br>**Observ.**|**Validación**|
|---|---|---|
|||receptor corresponde a un sujeto fallecido, sin<br>sucesión indivisa registrada.  Se debe emitir una<br>Nota de Crédito o anular la operación, según<br>corresponda.|



##### **Verificaciones que se realizan sobre el elemento <CbtesAsoc>** 

##### **Validaciones Excluyentes** 

|**Campo**|**Código de Error**|**Validación**|
|---|---|---|
|CbtesAsoc|800|Si envía CbtesAsoc, CbteAsoc es obligatorio y<br>no debe estar vacío.|
|PtoVta|802|De enviarse el tag CbtesAsoc, CbteAsoc debe<br>enviarse con PtoVta mayor a 0 y < a 99999|
|Nro|803|De enviarse el tag CbtesAsoc, CbteAsoc debe<br>enviarse con Nro mayor a 0 y menor a<br>99999999|
|Tipo / PtoVta / Nro|804|Los comprobantes informados no podrán<br>repetirse.|
|Tipo|805|De enviarse el tag CbtesAsoc, CbteAsoc debe<br>enviarse con Tipo mayor a 0|
|CbteTipo / CbtesAsoc|807|CbtesAsoc es opcional, solamente podrá<br>informarse si CbteTipo es igual a 1, 2, 3, 6, 7,<br>8, 12, 13, 51, 52, 53, 63, 64, 201, 202, 203,<br>206, 207, 208, 211, 212, 213.|
|<CbteAsoc><Cuit>|808|Si informa Cuit en comprobantes asociados,<br>no informar en blanco, el mismo debe ser un<br>valor de 11 caracteres numericos. Para<br>comprobante del tipo MiPyMEs (FCE) del tipo<br>débito o crédito es obligatorio informar el<br>campo.|
|CbteTipo / CbtesAsoc|812|Para comprobantes MiPyMEs (FCE) 201, 206<br>o 211 puede asociarse los comprobantes (91,<br>990, 991, 993, 994, 995).<br>Para comprobantes MiPyMEs(FCE)A 202y|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0161-00.png)


|||203, puede asociar 201,202 o 203.<br>Para comprobantes MiPyMEs (FCE) B 207,<br>208 puede asociar 206, 207, 208.<br>Para comprobantes MiPyMEs (FCE) C 212,<br>213 puede asociarse 211, 212, 213.|
|---|---|---|
|<Opcionales><Id>|813|Si intenta informar datos opcionales según<br>Resolución General, recordar que en un<br>mismo comprobante solo puede informar<br>identificadores opcionales para solo 1<br>resolución por comprobante.|



##### **Validaciones NO Excluyentes** 

|**Campo**|**Código de Observ.**|**Validación**|
|---|---|---|
|||Obligatorio.  Deberá ser igual a 1, 2, 3, 04, 05, 34,<br>39, 60, 63, 88 o 991  si el tipo de comprobante<br>que se informa es igual a 2 ó 3.<br>Deberá ser igual a 6, 7, 8, 09, 10, 35, 40, 61, 64 ,88<br>o 991 si el tipo de comprobante que se informa es<br>igual a 7 ú 8.|
|Tipo|806|Deberá ser igual a 11, 12, 13, 15 si el tipo de<br>comprobante que informa es igual a 12 o 13<br>Deberá ser igual a 51, 52, 53, 54  si el tipo de<br>comprobante que se informa es igual a 52 o 53.<br>Deberá ser 91, 88, 988, 990, 991, 993, 994, 995,<br>996, 997 si el tipo de comprobante que se informa<br>es 1, 6 o 51|
|Tipo/ PtoVta / Nro|801|Si el punto de venta del comprobante asociado<br>(campo PtoVta de CbtesAsoc) es electrónico, el<br>número de comprobante debe obrar en las bases<br>del organismo para el punto de venta y tipo de<br>comprobante informado.|
|<CbteAsoc><Tipo> /<br><CbteAsoc><PtoVta> /<br><CbteAsoc><Nro>|809|Si informa comprobantes asociados, y sus códigos<br>son 91, 88, 988, 990, 991, 993, 994, 995, 996, 997,<br>los mismos deben encontrarse registrados.|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0162-00.png)


|<CbteAsoc><Tipo> /<br><CbteAsoc><PtoVta> /<br><CbteAsoc><Nro>|810|Si informa comprobantes asociados, y sus códigos<br>son 91, 88, 988, 990, 991, 993, 994, 995, 996, 997,<br>los mismos deben encontrarse confirmados.|
|---|---|---|
|||Si informa comprobantes asociados y sus códigos|
|<DocTipo> / <DocNro><br><CbteAsoc><Cuit>|811|son 91, 88, 988, 990, 991, 993, 994, 995, 996, 997,<br>el receptor del comprobante debe ser igual al<br>receptor del comprobante asociado.|



##### **Controles que se realizan sobre el elemento <Tributo>** 

##### **Validaciones Excluyentes** 

|**Campo**|**Código de Error**|**Validación**|
|---|---|---|
|Id|900|Obligatorio. Valores permitidos: consultar método<br>FEParamGetTiposTributos|
|Desc|908|Opcional.  Debe informarse si <codigo> es igual a 99.|
|Importe|907|El valor informado debe ser mayor o igual a 0.<br>El campo Importe de Tributos soporta 13 números para<br>la parte entera y 2 para los decimales.|
|BaseImp|905|El campo BaseImp en Tributo es obligatorio, mayor o<br>igual 0 cero.<br>El campo BaseImp de Tributos soporta 13 números para<br>la parte entera y 2 para los decimales.|
|Alic|906|El campo Alic en Tributo es obligatorio, mayor o igual  0<br>cero.<br>El campo Alic de Tributos soporta 3 números para la<br>parte entera y 2 para los decimales.|



##### **Controles que se realizan sobre el elemento <IVA>** 

##### **Validaciones Excluyentes** 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0163-00.png)


|**Campo**|**Código de Error**|**Validación**|
|---|---|---|
|Id|1000|Consultar el método FEParamGetTiposIva. Es opcional<br>para comprobantes 2, 3, 7, 8.|
|Id|1003|El  campo  Id en AlicIVA no debe repetirse. Deberá<br>totalizarse por alícuota.|
|Importe|1008|El  campo  Importe  en AlicIVA es obligatorio , mayor o<br>igual  0 cero.<br>El campo Importe de AlicIva soporta 13 números para la<br>parte entera y 2 para los decimales.|
|BaseImp<br>**alidaciones NO Exclu**|1009<br>**yentes**|El  campo  BaseImp  en AlicIVA es obligatorio  y debe ser<br>mayor a 0 cero. Excepto para comprobantes 2, 3, 7, 8<br>que puede ser cero o no ser informado.<br>El campo BaseImp de AlicIva soporta 13 números para<br>la parte entera y 2 para los decimales.|
|**Campo**|**Código de**<br>**Observ.**|**Validación**|
|Importe / AlicIva /<br>BaseImp|1006|Los importes informados en AlicIVA no se corresponden<br>con los porcentajes. Excepto para comprobantes 2, 3, 7,<br>8 que puede ser cero o no ser informado.<br>Margen de error:<br>Error relativo porcentual deberá ser <= 0.01% o el error<br>absoluto <=0.01|



##### **Validaciones NO Excluyentes** 

##### **Controles que se realizan sobre el elemento <Opcionales>** 

##### **Validaciones Excluyentes** 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0164-00.png)


|**Campo**|**Código de Error**|**Validación**|
|---|---|---|
|Id|1100|El  campo Id en Opcionales es obligatorio  y debe ser<br>igual a 2 (Régimen de Promoción Industrial).|
|Id|1101|El  campo Id en Opcionales es obligatorio  y no debe<br>repetirse.|
|Valor|1105|El  campo Valor en Opcionales es obligatorio.|
|<Opcionales><Opcional<br>><Id><Valor>|1103|Si envía Opcionales, Opcional, Id y Valor son<br>obligatorios.|
|Valor|1104|Si selecciona Id = 2 el valor ingresado debe ser un<br>numérico de 8 (ocho) dígitos mayor o igual a 0 (cero).|



##### **Validaciones NO Excluyentes** 

|**Campo**|**Código de**<br>**Observ.**|**Validación**|
|---|---|---|
|||Si Id = 2 y el comprobante corresponde a una actividad<br>alcanzada por el beneficio de Promoción Industrial en el<br>campo <Valor> se deberá informar el número<br>ii|
|Valor|1106|identificatorio del proyecto (el mismo deberá corresponder<br>a la cuit emisora del comprobante), si no corresponde a<br>una actividad alcanzada por el beneficio el campo <Valor><br>deberá ser 0 (cero).|



##### **Controles que se realizan sobre el elemento <Actividades>** 

##### **Validaciones Excluyentes** 

|<FeCAEARegInfReq><Actividades><Actividad>|16000|Si envía estructura de Actividades,<br>Actividad es obligatorio enviarlo.|
|---|---|---|
|<FeCAEARegInfReq><Actividades><Actividad><Id>|16001|Si envía estructura de Actividades,<br>Actividad es obligatorio enviarlo y no<br>debe estar vacío.|
|<FeCAEARegInfReq><Actividades><Actividad><Id>|16002|El identificador de actividad<br>informado tieneque ser una de las|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0165-00.png)


|||actividades habilitadas. Consultar<br>método FEParamGetActividades.|
|---|---|---|
|<FeCAEARegInfReq><Actividades><Actividad><Id>|16003|De enviarse el tag Actividades, las<br>actividades no deben repetirse.|
|<FeCAEARegInfReq><Actividades><Actividad><Id>|16004|De enviarse actividades, las mismas<br>no deben corresponder a distintos<br>grupos según RG. Es decir, si informa<br>actividades Cárnicas, no pueden estar<br>combinadas con actividades<br>Harineras, de Tabaco, etc.|
|<FeCAEARegInfReq><Actividades><Actividad><Id>|16005|De enviarse actividades, las mismas<br>deben encontrarse activas para el<br>emisor del comprobante. Ver método<br>FEParamGetActividades.|
|<FeCAEARegInfReq><Actividades><Actividad><Id> /<br><Concepto>|16006|De enviarse actividades<br>pertenecientes al grupo de<br>actividades Cárnicas, las mismas<br>deben enviarse con comprobantes<br>con Concepto del tipo Producto o<br>Productos y Servicios.|



##### **Controles que se realizan sobre el elemento <Actividades> y <CbtesAsoc> Validaciones Excluyentes** 

|<FeCAEARegInfReq><Actividades><Actividad><Id><br>/<CbtesAsoc><CbteAsoc><Tipo>|16007|Si las actividades informadas<br>corresponden a actividades Cárnicas,<br>informar remito asociado 995 -<br>Remito Electrónico Cárnico.|
|---|---|---|
|<FeCAEARegInfReq><Actividades><Actividad><Id><br>/<CbtesAsoc><CbteAsoc><Tipo>|16008|Si las actividades informadas<br>corresponden a actividades Harinas,<br>informar remito asociado 993 -<br>Remito Electrónico Harinero -<br>Automotor o|
|||994 - Remito Electrónico Harinero -<br>Ferroviario.|
|<FeCAEARegInfReq><Actividades><Actividad><Id><br>/<CbtesAsoc><CbteAsoc><Tipo>|16009|Si las actividades informadas<br>corresponden a actividades Tabaco<br>en Hebras, informar remito asociado<br>88 - Remito Electrónico de Tabaco|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0166-00.png)


|<FeCAEARegInfReq><Actividades><Actividad><Id><br>/<CbtesAsoc><CbteAsoc><Tipo>|16007|Si las actividades informadas<br>corresponden a actividades Cárnicas,<br>informar remito asociado 995 -<br>Remito Electrónico Cárnico.|
|---|---|---|
|||Acondicionado.|
|<FeCAEARegInfReq><Actividades><Actividad><Id><br>/<CbtesAsoc><CbteAsoc><Tipo>|16010|Si informa remito 995 - Remito<br>Electrónico Cárnico, es obligatorio<br>informar una actividad Cárnica.|
|<FeCAEARegInfReq><Actividades><Actividad><Id><br>/<CbtesAsoc><CbteAsoc><Tipo>|16011|Si informa remito 993 - Remito<br>Electrónico Harinero - Automotor o<br>994 - Remito Electrónico Harinero –<br>Ferroviario, es obligatgorio informar<br>una actividad Harinera.|
|<FeCAEARegInfReq><Actividades><Actividad><Id><br>/<CbtesAsoc><CbteAsoc><Tipo>|16012|Si informa remito 88 - Remito<br>Electrónico de Tabaco<br>Acondicionado., es obligatorio<br>informar una actividad<br>correspondiente a Tabaco<br>Acondicionado.|
|<FeCAEARegInfReq><Actividades><Actividad><Id><br>/<CbtesAsoc><CbteAsoc|16013|Si informa actividades indicadas en<br>la RG, es obligatorio informar<br>comprobantes asociados.|
|<CbteAsoc><Tipo> / <CbteAsoc><PtoVta> /<br><CbteAsoc><Nro>|16014|Si informa comprobantes asociados,<br>y sus códigos corresponden a 91, 88,<br>988, 990, 991, 993, 994, 995, 996,<br>997, los mismos no deben<br>encontrarse asociado a otro<br>comprobante.|



#### **Operatoria ante errores** 

Metodología sugerida ante el rechazo de un requerimiento con múltiples comprobantes: 

Suponiendo  que se envían 100 comprobantes en un request y  el  mismo  es de Facturas A, punto  de venta 1 y los comprobantes son desde el número  51 al  150, se nos plantean 3 situaciones. 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0167-00.png)


- Aceptación total: donde, cada uno de  los 100  comprobantes fue aprobado. El campo Resultado será igual A 

- Rechazo  total: se puede dar por  dos grandes causas, una por problemas del emisor y/o inconsistencia en la cabecera, y otra por el  rechazo  de cada uno de los 100 comprobantes. En el primer caso el response contendrá solamente en  el  tag Errors con todas las causas involucradas; en el  segundo  caso se incluirá el tag FeCabResp, FeDetResp y Observaciones o Errors con el  motivo de rechazo de cada uno de los comprobantes.  El campo Resultado será igual a R. 

- Rechazo parcial: se da cuando alguno de los comprobantes incluidos en el  request es rechazado. A modo  de ejemplo y con los parámetros antes descriptos,  se aprueban los comprobantes del  51 al 100, 101 saldrá rechazado y del 102 al  150 saldrá como no procesado; esto se debe a que como debe existir correlatividad numérica y de fecha, ante una inconsistencia los comprobantes subsiguientes también se rechazaran. Si se diese este caso, y para proseguir con la autorización de comprobantes se deberá subsanar los errores del comprobante 102 y así  enviar un nuevo  request. El campo Resultado será igual a P. 

Operatoria con errores de comunicación: 

En el diseño del WsfeV1 se ha previsto que dada la complejidad actual de las comunicacionespueden ocurrir interrupciones en la comunicación entre el cliente y el WsfeV1 básicamente, el problema podría resumirse al siguiente escenario: el cliente envía una solicitud de informar comprobantes con CAEA y se queda esperando una respuesta que no llega, hasta que transcurrido algún tiempo, se produce una condición de time-out. 

En ese caso, el usuario no sabrá si la solicitud le llegó al WsfeV1 y fue procesado fallando la comunicación durante el retorno, o bien si la falla ocurrió durante el envío de la solicitud y simplemente WsfeV1 nunca la recibió. 

En el segundo caso, con simplemente enviar la misma solicitud todo quedaría resuelto, pero en el primer caso, si el cliente envía nuevamente la misma solicitud para la/s misma/s factura, WsfeV1 devolvería un error de consecutividad puesto que en la base de datos de arca ese comprobante ya figura como emitido. 

Para estos casos, se utiliza el  método FECompConsultar, que dado  el tipo de comprobante, punto  de venta y numero  de comprobante, retorna toda la información enviada en  el método  de registración de comprobantes con CAEA  (FECAEARegInformativo)  más  el resultado (A: Aprobado), tipo de emisión  (en este caso CAEA), fecha de vencimiento, fecha de proceso y de corresponder las observaciones realizadas al comprobante. 

El WsfeV1 también ofrece un método para consultar el  último comprobante autorizado (FECompUltimoAutorizado) para un determinado tipo de comprobante y punto de venta. 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0168-00.png)


#### **Operatoria ante errores, Ejemplos** 

Se envía un request informando una Factura A.   La totalidad del comprobante es No Gravado. Sin errores. 

###### **REQUEST** 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECAEARegInformativo>
         <ar:Auth>
    <ar:Token>PD…</ar:Token>
            <ar:Sign>IT…</ar:Sign>
            <ar:Cuit>23000000004</ar:Cuit>
         </ar:Auth>
         <ar:FeCAEARegInfReq>
            <ar:FeCabReq>
               <ar:CantReg>1</ar:CantReg>
               <ar:PtoVta>9800</ar:PtoVta>
               <ar:CbteTipo>1</ar:CbteTipo>
            </ar:FeCabReq>
            <ar:FeDetReq>
               <ar:FECAEADetRequest>
                  <ar:Concepto>1</ar:Concepto>
                  <ar:DocTipo>80</ar:DocTipo>
                  <ar:DocNro>30000000007</ar:DocNro>
                  <ar:CbteDesde>33</ar:CbteDesde>
                  <ar:CbteHasta>33</ar:CbteHasta>
                  <ar:CbteFch>20110211</ar:CbteFch>
                  <ar:ImpTotal>100.00</ar:ImpTotal>
                  <ar:ImpTotConc>100.00</ar:ImpTotConc>
                  <ar:ImpNeto>0</ar:ImpNeto>
                  <ar:ImpOpEx>0.00</ar:ImpOpEx>
                  <ar:ImpIva>0</ar:ImpIva>
                  <ar:ImpTrib>0</ar:ImpTrib>
                  <ar:MonId>PES</ar:MonId>
                  <ar:MonCotiz>1</ar:MonCotiz>
                  <ar:CondicionIVAReceptorId>1</ar:CondicionIVARecep-
torId>
                  <ar:CAEA>21064126523746</ar:CAEA>
               </ar:FECAEADetRequest>
            </ar:FeDetReq>
         </ar:FeCAEARegInfReq>
      </ar:FECAEARegInformativo>
   </soapenv:Body>
</soapenv:Envelope>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0169-00.png)


###### **RESPONSE** 

```
<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema">
   <soap:Body>
      <FECAEARegInformativoResponse
xmlns="http://ar.gov.afip.dif.FEV1/">
         <FECAEARegInformativoResult>
            <FeCabResp>
               <Cuit>23000000004</Cuit>
               <PtoVta>9800</PtoVta>
               <CbteTipo>1</CbteTipo>
               <FchProceso>20110306</FchProceso>
               <CantReg>1</CantReg>
<Resultado>A</Resultado>
               <Reproceso>N</Reproceso>
            </FeCabResp>
            <FeDetResp>
               <FECAEADetResponse>
                  <Concepto>1</Concepto>
                  <DocTipo>80</DocTipo>
                  <DocNro>30000000007</DocNro>
                  <CbteDesde>33</CbteDesde>
                  <CbteHasta>33</CbteHasta>
                  <CbteFch>20110211</CbteFch>
                  <Resultado>A</Resultado>
                  <CAEA>21064126523746</CAEA>
               </FECAEADetResponse>
            </FeDetResp>
         </FECAEARegInformativoResult>
      </FECAEARegInformativoResponse>
   </soap:Body>
</soap:Envelope>
```

Informa una Factura A.   La totalidad del comprobante es No Gravado, donde no se supera la totalidad de las validaciones de la CUIT emisora. 

###### **REQUEST** 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECAEARegInformativo>
         <ar:Auth>
    <ar:Token>PD…</ar:Token>
            <ar:Sign>IT…</ar:Sign>
<ar:Cuit>23000000000</ar:Cuit> CUIT no supera las
validaciones del ticket de acceso
         </ar:Auth>
         <ar:FeCAEARegInfReq>
            <ar:FeCabReq>
               <ar:CantReg>1</ar:CantReg>
               <ar:PtoVta>9800</ar:PtoVta>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0170-00.png)


```
               <ar:CbteTipo>1</ar:CbteTipo>
            </ar:FeCabReq>
            <ar:FeDetReq>
               <ar:FECAEADetRequest>
                  <ar:Concepto>1</ar:Concepto>
                  <ar:DocTipo>80</ar:DocTipo>
                  <ar:DocNro>30000000007</ar:DocNro>
                  <ar:CbteDesde>34</ar:CbteDesde>
                  <ar:CbteHasta>34</ar:CbteHasta>
                  <ar:CbteFch>20110211</ar:CbteFch>
                  <ar:ImpTotal>100.00</ar:ImpTotal>
                  <ar:ImpTotConc>100.00</ar:ImpTotConc>
                  <ar:ImpNeto>0</ar:ImpNeto>
                  <ar:ImpOpEx>0.00</ar:ImpOpEx>
                  <ar:ImpIva>0</ar:ImpIva>
                  <ar:ImpTrib>0</ar:ImpTrib>
                  <ar:MonId>PES</ar:MonId>
                  <ar:MonCotiz>1</ar:MonCotiz>
                  <ar:CondicionIVAReceptorId>1</ar:CondicionIVARecep-
torId>
                  <ar:CAEA>21064126523746</ar:CAEA>
               </ar:FECAEADetRequest>
            </ar:FeDetReq>
         </ar:FeCAEARegInfReq>
      </ar:FECAEARegInformativo>
   </soapenv:Body>
</soapenv:Envelope>
```

###### **RESPONSE** 

`<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema">` <mark>`<soap:Body>`</mark> `<FECAEARegInformativoResponse xmlns="http://ar.gov.afip.dif.FEV1/">` <mark>`<FECAEARegInformativoResult> <Errors>` </mark> <mark>`ERROR <Err> <Code>600</Code>`</mark> `<Msg>ValidacionDeToken: No apareció CUIT en lista de relaciones: 23000000000</Msg>` <mark>`</Err> </Errors> </FECAEARegInformativoResult> </FECAEARegInformativoResponse> </soap:Body> </soap:Envelope>`</mark> 

Informa una Factura A, con error en la cabecera (FeCabReq) del comprobante, tipo de comprobante inválido.  Genera un Rechazo del comprobante. 

###### **REQUEST** 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0171-00.png)


`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ar="http://ar.gov.afip.dif.FEV1/">` <mark>`<soapenv:Header/> <soapenv:Body> <ar:FECAEARegInformativo> <ar:Auth> <ar:Token>PD..</ar:Token> <ar:Sign>IT…</ar:Sign> <ar:Cuit>23000000004</ar:Cuit> </ar:Auth> <ar:FeCAEARegInfReq> <ar:FeCabReq> <ar:CantReg>1</ar:CantReg> <ar:PtoVta>9800</ar:PtoVta>`</mark> `<ar:CbteTipo>0</ar:CbteTipo>` <mark></mark> <mark>`Tipo de Comprobante Inválido </ar:FeCabReq> <ar:FeDetReq> <ar:FECAEADetRequest> <ar:Concepto>1</ar:Concepto> <ar:DocTipo>80</ar:DocTipo> <ar:DocNro>30000000007</ar:DocNro> <ar:CbteDesde>34</ar:CbteDesde> <ar:CbteHasta>34</ar:CbteHasta> <ar:CbteFch>20110211</ar:CbteFch> <ar:ImpTotal>100.00</ar:ImpTotal> <ar:ImpTotConc>100.00</ar:ImpTotConc> <ar:ImpNeto>0</ar:ImpNeto> <ar:ImpOpEx>0.00</ar:ImpOpEx> <ar:ImpIva>0</ar:ImpIva> <ar:ImpTrib>0</ar:ImpTrib> <ar:MonId>PES</ar:MonId> <ar:MonCotiz>1</ar:MonCotiz>`</mark> `<ar:CondicionIVAReceptorId>1</ar:CondicionIVAReceptorId>` <mark>`<ar:CAEA>21064126523746</ar:CAEA> </ar:FECAEADetRequest> </ar:FeDetReq> </ar:FeCAEARegInfReq> </ar:FECAEARegInformativo> </soapenv:Body> </soapenv:Envelope>`</mark> 

###### **RESPONSE** 

```
<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema">
   <soap:Body>
      <FECAEARegInformativoResponse
xmlns="http://ar.gov.afip.dif.FEV1/">
         <FECAEARegInformativoResult>
            <FeCabResp>
               <Cuit>23000000004</Cuit>
               <PtoVta>9800</PtoVta>
               <CbteTipo>0</CbteTipo>
               <FchProceso>20110306</FchProceso>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0172-00.png)


<mark>`<CantReg>1</CantReg> <Resultado>R</Resultado>` </mark> <mark>`Rechazo <Reproceso>N</Reproceso> </FeCabResp> <FeDetResp> <FECAEADetResponse> <Concepto>1</Concepto> <DocTipo>80</DocTipo> <DocNro>30000000007</DocNro> <CbteDesde>34</CbteDesde> <CbteHasta>34</CbteHasta> <CbteFch>20110211</CbteFch> <Resultado>R</Resultado> <CAEA>21064126523746</CAEA> </FECAEADetResponse> </FeDetResp> <Errors>` </mark> <mark>`Detalle del error <Err> <Code>700</Code>`</mark> `<Msg>Campo CbteTipo no se corresponde con alguno de los habilitados 1, 2 ,3, 6, 7 u 8.</Msg>` <mark>`</Err> </Errors> </FECAEARegInformativoResult> </FECAEARegInformativoResponse> </soap:Body> </soap:Envelope>`</mark> 

Informa una Factura A, con error en el detalle (FeDetReq) del comprobante tipo de concepto inválido.  Genera un Rechazo del comprobante 

###### **REQUEST** 

`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ar="http://ar.gov.afip.dif.FEV1/">` <mark>`<soapenv:Header/> <soapenv:Body> <ar:FECAEARegInformativo> <ar:Auth> <ar:Token>PD..</ar:Token> <ar:Sign>IT…</ar:Sign> <ar:Cuit>23000000004</ar:Cuit> </ar:Auth> <ar:FeCAEARegInfReq> <ar:FeCabReq> <ar:CantReg>1</ar:CantReg> <ar:PtoVta>9800</ar:PtoVta> <ar:CbteTipo>1</ar:CbteTipo> </ar:FeCabReq> <ar:FeDetReq> <ar:FECAEADetRequest> <ar:Concepto>4</ar:Concepto>` </mark> <mark>`4 valor no permitido <ar:DocTipo>80</ar:DocTipo> <ar:DocNro>30000000007</ar:DocNro> <ar:CbteDesde>34</ar:CbteDesde> <ar:CbteHasta>34</ar:CbteHasta>`</mark> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0173-00.png)


```
                  <ar:CbteFch>20110211</ar:CbteFch>
                  <ar:ImpTotal>100.00</ar:ImpTotal>
                  <ar:ImpTotConc>100.00</ar:ImpTotConc>
                  <ar:ImpNeto>0</ar:ImpNeto>
                  <ar:ImpOpEx>0.00</ar:ImpOpEx>
                  <ar:ImpIva>0</ar:ImpIva>
                  <ar:ImpTrib>0</ar:ImpTrib>
                  <ar:MonId>PES</ar:MonId>
                  <ar:MonCotiz>1</ar:MonCotiz>
                  <ar:CondicionIVAReceptorId>1</ar:CondicionIVARecep-
torId>
                  <ar:CAEA>21064126523746</ar:CAEA>
               </ar:FECAEADetRequest>
            </ar:FeDetReq>
         </ar:FeCAEARegInfReq>
      </ar:FECAEARegInformativo>
   </soapenv:Body>
</soapenv:Envelope>
```

###### **RESPONSE** 

`<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema">` <mark>`<soap:Body>`</mark> `<FECAEARegInformativoResponse xmlns="http://ar.gov.afip.dif.FEV1/">` <mark>`<FECAEARegInformativoResult> <FeCabResp> <Cuit>23000000004</Cuit> <PtoVta>9800</PtoVta> <CbteTipo>1</CbteTipo> <FchProceso>20110306</FchProceso> <CantReg>1</CantReg> <Resultado>R</Resultado>` </mark> <mark>`Rechazo <Reproceso>N</Reproceso> </FeCabResp> <FeDetResp> <FECAEADetResponse> <Concepto>4</Concepto> <DocTipo>80</DocTipo> <DocNro>30000000007</DocNro> <CbteDesde>34</CbteDesde> <CbteHasta>34</CbteHasta> <CbteFch>20110211</CbteFch> <Resultado>R</Resultado> <Observaciones>` </mark> <mark>`Detalle de la causa del rechazo <Obs> <Code>713</Code>`</mark> `<Msg>El campo  Concepto  es obligatorio  y debe  corresponder con algún valor devuelto  por  el  método FEParamGetTiposConcepto</Msg>` <mark>`</Obs> </Observaciones> <CAEA>21064126523746</CAEA> </FECAEADetResponse>`</mark> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0174-00.png)


```
            </FeDetResp>
         </FECAEARegInformativoResult>
      </FECAEARegInformativoResponse>
   </soap:Body>
</soap:Envelope>
```

Informa una Factura A, con error en el detalle del comprobante (FeDetReq) que no supera alguna de las validaciones No Excluyentes.  Genera una Aprobación del comprobante con Observaciones. 

###### **REQUEST** 

`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ar="http://ar.gov.afip.dif.FEV1/">` <mark>`<soapenv:Header/> <soapenv:Body> <ar:FECAEARegInformativo> <ar:Auth> <ar:Token>PD..</ar:Token> <ar:Sign>IT…</ar:Sign> <ar:Cuit>23000000004</ar:Cuit> </ar:Auth> <ar:FeCAEARegInfReq> <ar:FeCabReq> <ar:CantReg>1</ar:CantReg> <ar:PtoVta>9800</ar:PtoVta> <ar:CbteTipo>1</ar:CbteTipo> </ar:FeCabReq> <ar:FeDetReq> <ar:FECAEADetRequest> <ar:Concepto>1</ar:Concepto> <ar:DocTipo>80</ar:DocTipo> <ar:DocNro>30000000007</ar:DocNro> <ar:CbteDesde>34</ar:CbteDesde> <ar:CbteHasta>34</ar:CbteHasta> <ar:CbteFch>20110211</ar:CbteFch>`</mark> `<ar:ImpTotal>101.00</ar:ImpTotal>` <mark></mark> <mark>`Importe total incorrecto <ar:ImpTotConc>100.00</ar:ImpTotConc> <ar:ImpNeto>0</ar:ImpNeto> <ar:ImpOpEx>0.00</ar:ImpOpEx> <ar:ImpIva>0</ar:ImpIva> <ar:ImpTrib>0</ar:ImpTrib> <ar:MonId>PES</ar:MonId> <ar:MonCotiz>1</ar:MonCotiz>`</mark> `<ar:CondicionIVAReceptorId>1</ar:CondicionIVAReceptorId>` <mark>`<ar:CAEA>21064126523746</ar:CAEA> </ar:FECAEADetRequest> </ar:FeDetReq> </ar:FeCAEARegInfReq> </ar:FECAEARegInformativo> </soapenv:Body> </soapenv:Envelope>`</mark> 

**RESPONSE** 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0175-00.png)


`<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema">` <mark>`<soap:Body>`</mark> `<FECAEARegInformativoResponse xmlns="http://ar.gov.afip.dif.FEV1/">` <mark>`<FECAEARegInformativoResult> <FeCabResp> <Cuit>23000000004</Cuit> <PtoVta>9800</PtoVta> <CbteTipo>1</CbteTipo> <FchProceso>20110306</FchProceso> <CantReg>1</CantReg> <Resultado>A</Resultado>` </mark> <mark>`Aprobado <Reproceso>N</Reproceso> </FeCabResp> <FeDetResp> <FECAEADetResponse> <Concepto>1</Concepto> <DocTipo>80</DocTipo> <DocNro>30000000007</DocNro> <CbteDesde>34</CbteDesde> <CbteHasta>34</CbteHasta> <CbteFch>20110211</CbteFch> <Resultado>A</Resultado> <Observaciones>` </mark> <mark>`Con Observaciones <Obs> <Code>724</Code>`</mark> `<Msg>El campo  'Importe Total' ImpTotal, debe ser igual  a la  suma de ImpTotConc + ImpNeto + ImpOpEx + ImpTrib + ImpIVA.</Msg>` <mark>`</Obs> </Observaciones> <CAEA>21064126523746</CAEA> </FECAEADetResponse> </FeDetResp> </FECAEARegInformativoResult> </FECAEARegInformativoResponse> </soap:Body> </soap:Envelope>`</mark> 

Se envía un Request con tres Facturas A, que superan la totalidad de las validaciones. Genera una aprobación total de la solicitud. 

###### **REQUEST** 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECAEARegInformativo>
         <ar:Auth>
    <ar:Token>PD…</ar:Token>
            <ar:Sign>jd..</ar:Sign>
            <ar:Cuit>23000000004</ar:Cuit>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0176-00.png)


```
         </ar:Auth>
         <ar:FeCAEARegInfReq>
            <ar:FeCabReq>
               <ar:CantReg>3</ar:CantReg>
               <ar:PtoVta>9800</ar:PtoVta>
               <ar:CbteTipo>1</ar:CbteTipo>
            </ar:FeCabReq>
            <ar:FeDetReq>
               <ar:FECAEADetRequest>
                  <ar:Concepto>1</ar:Concepto>
                  <ar:DocTipo>80</ar:DocTipo>
                  <ar:DocNro>30000000007</ar:DocNro>
                  <ar:CbteDesde>35</ar:CbteDesde>
                  <ar:CbteHasta>35</ar:CbteHasta>
                  <ar:CbteFch>20110211</ar:CbteFch>
                  <ar:ImpTotal>200.00</ar:ImpTotal>
                  <ar:ImpTotConc>100.00</ar:ImpTotConc>
                  <ar:ImpNeto>0</ar:ImpNeto>
                  <ar:ImpOpEx>100.00</ar:ImpOpEx>
                  <ar:ImpIva>0</ar:ImpIva>
                  <ar:ImpTrib>0</ar:ImpTrib>
                  <ar:MonId>PES</ar:MonId>
                  <ar:MonCotiz>1</ar:MonCotiz>
                  <ar:CondicionIVAReceptorId>1</ar:CondicionIVARecep-
torId>
                  <ar:CAEA>21064126523746</ar:CAEA>
               </ar:FECAEADetRequest>
               <ar:FECAEADetRequest>
                  <ar:Concepto>1</ar:Concepto>
                  <ar:DocTipo>80</ar:DocTipo>
                  <ar:DocNro>30000000007</ar:DocNro>
                  <ar:CbteDesde>36</ar:CbteDesde>
                  <ar:CbteHasta>36</ar:CbteHasta>
                  <ar:CbteFch>20110211</ar:CbteFch>
                  <ar:ImpTotal>101.00</ar:ImpTotal>
                  <ar:ImpTotConc>100.00</ar:ImpTotConc>
                  <ar:ImpNeto>0</ar:ImpNeto>
                  <ar:ImpOpEx>0.00</ar:ImpOpEx>
                  <ar:ImpIva>0</ar:ImpIva>
                  <ar:ImpTrib>1</ar:ImpTrib>
                  <ar:MonId>PES</ar:MonId>
                  <ar:MonCotiz>1</ar:MonCotiz>
                  <ar:Tributos>
                     <ar:Tributo>
                        <ar:Id>99</ar:Id>
                        <ar:Desc>Otro tributo</ar:Desc>
                        <ar:BaseImp>100</ar:BaseImp>
                        <ar:Alic>1</ar:Alic>
                        <ar:Importe>1</ar:Importe>
                     </ar:Tributo>
                  </ar:Tributos>
                  <ar:CAEA>21064126523746</ar:CAEA>
               </ar:FECAEADetRequest>
               <ar:FECAEADetRequest>
                  <ar:Concepto>1</ar:Concepto>
                  <ar:DocTipo>80</ar:DocTipo>
                  <ar:DocNro>30000000007</ar:DocNro>
                  <ar:CbteDesde>37</ar:CbteDesde>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0177-00.png)


```
                  <ar:CbteHasta>37</ar:CbteHasta>
                  <ar:CbteFch>20110211</ar:CbteFch>
                  <ar:ImpTotal>100.00</ar:ImpTotal>
                  <ar:ImpTotConc>0.00</ar:ImpTotConc>
                  <ar:ImpNeto>0</ar:ImpNeto>
                  <ar:ImpOpEx>100.00</ar:ImpOpEx>
                  <ar:ImpIva>0</ar:ImpIva>
                  <ar:ImpTrib>0</ar:ImpTrib>
                  <ar:MonId>PES</ar:MonId>
                  <ar:MonCotiz>1</ar:MonCotiz>
                  <ar:CAEA>21064126523746</ar:CAEA>
               </ar:FECAEADetRequest>
            </ar:FeDetReq>
         </ar:FeCAEARegInfReq>
      </ar:FECAEARegInformativo>
   </soapenv:Body>
</soapenv:Envelope>
```

###### **RESPONSE** 

`<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema">` <mark>`<soap:Body>`</mark> `<FECAEARegInformativoResponse xmlns="http://ar.gov.afip.dif.FEV1/">` <mark>`<FECAEARegInformativoResult> <FeCabResp> <Cuit>23000000004</Cuit> <PtoVta>9800</PtoVta> <CbteTipo>1</CbteTipo> <FchProceso>20110308</FchProceso> <CantReg>3</CantReg> <Resultado>A</Resultado>` </mark> <mark>`Aprobación total del envío <Reproceso>N</Reproceso> </FeCabResp> <FeDetResp> <FECAEADetResponse> <Concepto>1</Concepto> <DocTipo>80</DocTipo> <DocNro>30000000007</DocNro> <CbteDesde>35</CbteDesde> <CbteHasta>35</CbteHasta> <CbteFch>20110211</CbteFch> <Resultado>A</Resultado>` </mark> <mark>`Aprobación del comprob. <CAEA>21064126523746</CAEA> </FECAEADetResponse> <FECAEADetResponse> <Concepto>1</Concepto> <DocTipo>80</DocTipo> <DocNro>30000000007</DocNro> <CbteDesde>36</CbteDesde> <CbteHasta>36</CbteHasta> <CbteFch>20110211</CbteFch> <Resultado>A</Resultado>` </mark> <mark>`Aprobación del comprob.`</mark> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0178-00.png)


<mark>`<CAEA>21064126523746</CAEA> </FECAEADetResponse> <FECAEADetResponse> <Concepto>1</Concepto> <DocTipo>80</DocTipo> <DocNro>30000000007</DocNro> <CbteDesde>36</CbteDesde> <CbteHasta>36</CbteHasta> <CbteFch>20110211</CbteFch> <Resultado>A</Resultado>` </mark> <mark>`Aprobación del comprob. <CAEA>21064126523746</CAEA> </FECAEADetResponse> </FeDetResp> </FECAEARegInformativoResult> </FECAEARegInformativoResponse> </soap:Body> </soap:Envelope>`</mark> 

Se envía un Request con tres Facturas A (número 38, 39 y 40), donde la número  38 supera todas las validaciones excluyentes y la número 39 no supera una de las validaciones excluyentes. Genera una aprobación parcial de la solicitud, el comprobante 38 es aprobado, el 39 rechazado y el 40 no es procesado generando su rechazo. 

###### **REQUEST** 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECAEARegInformativo>
         <ar:Auth>
    <ar:Token>PD…</ar:Token>
            <ar:Sign>jd..</ar:Sign>
            <ar:Cuit>23000000004</ar:Cuit>
         </ar:Auth>
         <ar:FeCAEARegInfReq>
            <ar:FeCabReq>
               <ar:CantReg>3</ar:CantReg>
               <ar:PtoVta>9800</ar:PtoVta>
               <ar:CbteTipo>1</ar:CbteTipo>
            </ar:FeCabReq>
            <ar:FeDetReq>
               <ar:FECAEADetRequest>
                  <ar:Concepto>1</ar:Concepto>
                  <ar:DocTipo>80</ar:DocTipo>
                  <ar:DocNro>30000000007</ar:DocNro>
                  <ar:CbteDesde>38</ar:CbteDesde>
                  <ar:CbteHasta>38</ar:CbteHasta>
                  <ar:CbteFch>20110211</ar:CbteFch>
                  <ar:ImpTotal>200.00</ar:ImpTotal>
                  <ar:ImpTotConc>100.00</ar:ImpTotConc>
                  <ar:ImpNeto>0</ar:ImpNeto>
                  <ar:ImpOpEx>100.00</ar:ImpOpEx>
                  <ar:ImpIva>0</ar:ImpIva>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0179-00.png)


<mark>`<ar:ImpTrib>0</ar:ImpTrib> <ar:MonId>PES</ar:MonId> <ar:MonCotiz>1</ar:MonCotiz>`</mark> `<ar:CondicionIVAReceptorId>1</ar:CondicionIVAReceptorId>` <mark>`<ar:CAEA>21064126523746</ar:CAEA> </ar:FECAEADetRequest> <ar:FECAEADetRequest> <ar:Concepto>1</ar:Concepto> <ar:DocTipo>80</ar:DocTipo> <ar:DocNro>30000000007</ar:DocNro> <ar:CbteDesde>39</ar:CbteDesde> <ar:CbteHasta>39</ar:CbteHasta> <ar:CbteFch>20110211</ar:CbteFch> <ar:ImpTotal>101.00</ar:ImpTotal> <ar:ImpTotConc>100.00</ar:ImpTotConc> <ar:ImpNeto>0</ar:ImpNeto> <ar:ImpOpEx>0.00</ar:ImpOpEx> <ar:ImpIva>0</ar:ImpIva>`</mark> `<ar:ImpTrib>1</ar:ImpTrib>` <mark></mark> <mark>`Se informa ImpTrib mayor a cero y no se informa el detalle <Tributos> <ar:MonId>PES</ar:MonId> <ar:MonCotiz>1</ar:MonCotiz>`</mark> `<ar:CondicionIVAReceptorId>1</ar:CondicionIVAReceptorId>` <mark>`<ar:CAEA>21064126523746</ar:CAEA> </ar:FECAEADetRequest> <ar:FECAEADetRequest> <ar:Concepto>1</ar:Concepto> <ar:DocTipo>80</ar:DocTipo> <ar:DocNro>30000000007</ar:DocNro> <ar:CbteDesde>40</ar:CbteDesde> <ar:CbteHasta>40</ar:CbteHasta> <ar:CbteFch>20110211</ar:CbteFch> <ar:ImpTotal>100.00</ar:ImpTotal> <ar:ImpTotConc>0.00</ar:ImpTotConc> <ar:ImpNeto>0</ar:ImpNeto> <ar:ImpOpEx>100.00</ar:ImpOpEx> <ar:ImpIva>0</ar:ImpIva> <ar:ImpTrib>0</ar:ImpTrib> <ar:MonId>PES</ar:MonId> <ar:MonCotiz>1</ar:MonCotiz>`</mark> `<ar:CondicionIVAReceptorId>1</ar:CondicionIVAReceptorId>` <mark>`<ar:CAEA>21064126523746</ar:CAEA> </ar:FECAEADetRequest> </ar:FeDetReq> </ar:FeCAEARegInfReq> </ar:FECAEARegInformativo> </soapenv:Body> </soapenv:Envelope>`</mark> 

###### **RESPONSE** 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0180-00.png)


`<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema">` <mark>`<soap:Body>`</mark> `<FECAEARegInformativoResponse xmlns="http://ar.gov.afip.dif.FEV1/">` <mark>`<FECAEARegInformativoResult> <FeCabResp> <Cuit>23000000004</Cuit> <PtoVta>9800</PtoVta> <CbteTipo>1</CbteTipo> <FchProceso>20110308</FchProceso> <CantReg>3</CantReg> <Resultado>P</Resultado>` </mark> <mark>`Aprobación Parcial de la solicitud <Reproceso>N</Reproceso> </FeCabResp> <FeDetResp> <FECAEADetResponse> <Concepto>1</Concepto> <DocTipo>80</DocTipo> <DocNro>30000000007</DocNro> <CbteDesde>38</CbteDesde> <CbteHasta>38</CbteHasta> <CbteFch>20110211</CbteFch> <Resultado>A</Resultado>` </mark> <mark>`Aprobación del Comprobante <CAEA>21064126523746</CAEA> </FECAEADetResponse> <FECAEADetResponse> <Concepto>1</Concepto> <DocTipo>80</DocTipo> <DocNro>30000000007</DocNro> <CbteDesde>39</CbteDesde> <CbteHasta>39</CbteHasta> <CbteFch>20110211</CbteFch> <Resultado>R</Resultado>` </mark> <mark>`Rechazo del Comprobante <Observaciones>` </mark> <mark>`Motivo del rechazo <Obs> <Code>900</Code>`</mark> `<Msg>Si ImpTrib es mayor a 0 el objeto Tributos y Tributo son obligatorios.</Msg>` <mark>`</Obs> </Observaciones> <CAEA>21064126523746</CAEA> </FECAEADetResponse> <FECAEADetResponse> <Concepto>1</Concepto> <DocTipo>80</DocTipo> <DocNro>30000000007</DocNro> <CbteDesde>40</CbteDesde> <CbteHasta>40</CbteHasta> <CbteFch>20110211</CbteFch>`</mark> `<Resultado>R</Resultado>` <mark></mark> <mark>`Rechazo del comprobante no fue procesado por haber sido rechazado el comprobante anterior <CAEA>21064126523746</CAEA> </FECAEADetResponse>`</mark> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0181-00.png)


```
            </FeDetResp>
         </FECAEARegInformativoResult>
      </FECAEARegInformativoResponse>
   </soap:Body>
</soap:Envelope>
```

Se envía un Request con tres Facturas A (número 39, 40 y 41), donde la información enviada en la cabecera del comprobante tiene alguna inconsistencia (se informa que el Request contiene dos comprobantes y se envían tres) entonces se genera un rechazo total de la solicitud. 

###### **REQUEST** 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECAEARegInformativo>
         <ar:Auth>
    <ar:Token>PD…</ar:Token>
            <ar:Sign>jd..</ar:Sign>
            <ar:Cuit>23000000004</ar:Cuit>
         </ar:Auth>
         <ar:FeCAEARegInfReq>
            <ar:FeCabReq>
               <ar:CantReg>2</ar:CantReg>
               <ar:PtoVta>9800</ar:PtoVta>
               <ar:CbteTipo>1</ar:CbteTipo>
            </ar:FeCabReq>
            <ar:FeDetReq>
               <ar:FECAEADetRequest>
                  <ar:Concepto>1</ar:Concepto>
                  <ar:DocTipo>80</ar:DocTipo>
                  <ar:DocNro>30000000007</ar:DocNro>
                  <ar:CbteDesde>39</ar:CbteDesde>
                  <ar:CbteHasta>39</ar:CbteHasta>
                  <ar:CbteFch>20110211</ar:CbteFch>
                  <ar:ImpTotal>200.00</ar:ImpTotal>
                  <ar:ImpTotConc>100.00</ar:ImpTotConc>
                  <ar:ImpNeto>0</ar:ImpNeto>
                  <ar:ImpOpEx>100.00</ar:ImpOpEx>
                  <ar:ImpIva>0</ar:ImpIva>
                  <ar:ImpTrib>0</ar:ImpTrib>
                  <ar:MonId>PES</ar:MonId>
                  <ar:MonCotiz>1</ar:MonCotiz>
                  <ar:CondicionIVAReceptorId>1</ar:CondicionIVARecep-
torId>
                  <ar:CAEA>21064126523746</ar:CAEA>
               </ar:FECAEADetRequest>
               <ar:FECAEADetRequest>
                  <ar:Concepto>1</ar:Concepto>
                  <ar:DocTipo>80</ar:DocTipo>
                  <ar:DocNro>30000000007</ar:DocNro>
                  <ar:CbteDesde>40</ar:CbteDesde>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0182-00.png)


```
                  <ar:CbteHasta>40</ar:CbteHasta>
                  <ar:CbteFch>20110211</ar:CbteFch>
                  <ar:ImpTotal>100.00</ar:ImpTotal>
                  <ar:ImpTotConc>100.00</ar:ImpTotConc>
                  <ar:ImpNeto>0</ar:ImpNeto>
                  <ar:ImpOpEx>0.00</ar:ImpOpEx>
                  <ar:ImpIva>0</ar:ImpIva>
                  <ar:ImpTrib>0</ar:ImpTrib>
                  <ar:MonId>PES</ar:MonId>
                  <ar:MonCotiz>1</ar:MonCotiz>
                  <ar:CondicionIVAReceptorId>1</ar:CondicionIVARecep-
torId>
                  <ar:CAEA>21064126523746</ar:CAEA>
               </ar:FECAEADetRequest>
               <ar:FECAEADetRequest>
                  <ar:Concepto>1</ar:Concepto>
                  <ar:DocTipo>80</ar:DocTipo>
                  <ar:DocNro>30000000007</ar:DocNro>
                  <ar:CbteDesde>41</ar:CbteDesde>
                  <ar:CbteHasta>41</ar:CbteHasta>
                  <ar:CbteFch>20110211</ar:CbteFch>
                  <ar:ImpTotal>100.00</ar:ImpTotal>
                  <ar:ImpTotConc>0.00</ar:ImpTotConc>
                  <ar:ImpNeto>0</ar:ImpNeto>
                  <ar:ImpOpEx>100.00</ar:ImpOpEx>
                  <ar:ImpIva>0</ar:ImpIva>
                  <ar:ImpTrib>0</ar:ImpTrib>
                  <ar:MonId>PES</ar:MonId>
                  <ar:MonCotiz>1</ar:MonCotiz>
                  <ar:CondicionIVAReceptorId>1</ar:CondicionIVARecep-
torId>
                  <ar:CAEA>21064126523746</ar:CAEA>
               </ar:FECAEADetRequest>
            </ar:FeDetReq>
         </ar:FeCAEARegInfReq>
      </ar:FECAEARegInformativo>
   </soapenv:Body>
</soapenv:Envelope>
```

###### **RESPONSE** 

`<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema">` <mark>`<soap:Body>`</mark> `<FECAEARegInformativoResponse xmlns="http://ar.gov.afip.dif.FEV1/">` <mark>`<FECAEARegInformativoResult> <FeCabResp> <Cuit>23000000004</Cuit> <PtoVta>9800</PtoVta> <CbteTipo>1</CbteTipo> <FchProceso>20110308</FchProceso> <CantReg>2</CantReg> <Resultado>R</Resultado>` </mark> <mark>`Rechazo total del envío <Reproceso>N</Reproceso>`</mark> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0183-00.png)


<mark>`</FeCabResp> <FeDetResp> <FECAEADetResponse> <Concepto>1</Concepto> <DocTipo>80</DocTipo> <DocNro>30000000007</DocNro> <CbteDesde>39</CbteDesde> <CbteHasta>39</CbteHasta> <CbteFch>20110211</CbteFch> <Resultado>R</Resultado> <CAEA>21064126523746</CAEA> </FECAEADetResponse> <FECAEADetResponse> <Concepto>1</Concepto> <DocTipo>80</DocTipo> <DocNro>30000000007</DocNro> <CbteDesde>40</CbteDesde> <CbteHasta>40</CbteHasta> <CbteFch>20110211</CbteFch> <Resultado>R</Resultado> <CAEA>21064126523746</CAEA> </FECAEADetResponse> <FECAEADetResponse> <Concepto>1</Concepto> <DocTipo>80</DocTipo> <DocNro>30000000007</DocNro> <CbteDesde>41</CbteDesde> <CbteHasta>41</CbteHasta> <CbteFch>20110211</CbteFch> <Resultado>R</Resultado> <CAEA>21064126523746</CAEA> </FECAEADetResponse> </FeDetResp> <Errors> <Err>` </mark> <mark>`Motivo del Rechazo <Code>10002</Code>`</mark> `<Msg>Campo CantReg debe ser igual a lo informado en detalle. Informado: 2, Enviado:3</Msg>` <mark>`</Err> </Errors> </FECAEARegInformativoResult> </FECAEARegInformativoResponse> </soap:Body> </soap:Envelope>`</mark> 

Se envía un Request con una Facturas B con Importe Gravado y alícuota de IVA al 21%, supera la totalidad de las validaciones.  El comprobante es aprobado. 

###### **REQUEST** 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0184-00.png)


<mark>`<soapenv:Body> <ar:FECAEARegInformativo> <ar:Auth> <ar:Token>PD…</ar:Token> <ar:Sign>jd..</ar:Sign> <ar:Cuit>23000000004</ar:Cuit> </ar:Auth> <ar:FeCAEARegInfReq> <ar:FeCabReq> <ar:CantReg>1</ar:CantReg> <ar:PtoVta>9800</ar:PtoVta> <ar:CbteTipo>6</ar:CbteTipo> </ar:FeCabReq> <ar:FeDetReq> <ar:FECAEADetRequest> <ar:Concepto>2</ar:Concepto> <ar:DocTipo>80</ar:DocTipo> <ar:DocNro>30000000007</ar:DocNro> <ar:CbteDesde>45</ar:CbteDesde> <ar:CbteHasta>45</ar:CbteHasta> <ar:CbteFch>20110211</ar:CbteFch> <ar:ImpTotal>121.00</ar:ImpTotal> <ar:ImpTotConc>0.00</ar:ImpTotConc> <ar:ImpNeto>100</ar:ImpNeto>` </mark> <mark>`Imp Neto Gravado <ar:ImpOpEx>0.00</ar:ImpOpEx> <ar:ImpIVA>21</ar:ImpIVA>` </mark> <mark>`Importe IVA liquidado <ar:ImpTrib>0</ar:ImpTrib> <ar:FchServDesde>20110101</ar:FchServDesde> <ar:FchServHasta>20110102</ar:FchServHasta> <ar:FchVtoPago>20110220</ar:FchVtoPago> <ar:MonId>PES</ar:MonId> <ar:MonCotiz>1</ar:MonCotiz>`</mark> `<ar:CondicionIVAReceptorId>1</ar:CondicionIVAReceptorId>` <mark>`<ar:Iva> <ar:AlicIva> <ar:Id>5</ar:Id>` </mark> <mark>`Alícuota de IVA 21% <ar:BaseImp>100</ar:BaseImp>` </mark> <mark>`Base Imponible para la Alícuota indicada en Id <ar:Importe>21</ar:Importe>` </mark> <mark>`Imp IVA liquidado </ar:AlicIva> </ar:Iva> <ar:CAEA>21064126523746</ar:CAEA> </ar:FECAEADetRequest> </ar:FeDetReq> </ar:FeCAEARegInfReq> </ar:FECAEARegInformativo> </soapenv:Body> </soapenv:Envelope>`</mark> 

###### **RESPONSE** 

```
<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema">
   <soap:Body>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0185-00.png)


```
      <FECAEARegInformativoResponse
xmlns="http://ar.gov.afip.dif.FEV1/">
         <FECAEARegInformativoResult>
            <FeCabResp>
               <Cuit>23000000004</Cuit>
               <PtoVta>9800</PtoVta>
               <CbteTipo>6</CbteTipo>
               <FchProceso>20110314</FchProceso>
               <CantReg>1</CantReg>
               <Resultado>A</Resultado>
               <Reproceso>N</Reproceso>
            </FeCabResp>
            <FeDetResp>
               <FECAEADetResponse>
                  <Concepto>2</Concepto>
                  <DocTipo>80</DocTipo>
                  <DocNro>30000000007</DocNro>
                  <CbteDesde>45</CbteDesde>
                  <CbteHasta>45</CbteHasta>
                  <CbteFch>20110211</CbteFch>
                  <Resultado>A</Resultado>
                  <CAEA>21064126523746</CAEA>
               </FECAEADetResponse>
            </FeDetResp>
         </FECAEARegInformativoResult>
      </FECAEARegInformativoResponse>
   </soap:Body>
</soap:Envelope>
```

Se envía un Request con una Facturas A con Importe Gravado, alícuota de IVA al 21%,  27% y al 0%,  Importes Exentos y No Gravados y con importes de Tributos (IIBB), supera la totalidad de las validaciones.  El comprobante es aprobado. 

###### **REQUEST** 

```
<soapenv:Envelope <soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECAEARegInformativo>
         <ar:Auth>
    <ar:Token>PD…</ar:Token>
            <ar:Sign>jd..</ar:Sign>
            <ar:Cuit>23000000004</ar:Cuit>
         </ar:Auth>
         <ar:FeCAEARegInfReq>
            <ar:FeCabReq>
               <ar:CantReg>1</ar:CantReg>
               <ar:PtoVta>9800</ar:PtoVta>
               <ar:CbteTipo>1</ar:CbteTipo>
            </ar:FeCabReq>
            <ar:FeDetReq>
               <ar:FECAEADetRequest>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0186-00.png)


<mark>`<ar:Concepto>1</ar:Concepto> <ar:DocTipo>80</ar:DocTipo> <ar:DocNro>30000000007</ar:DocNro> <ar:CbteDesde>40</ar:CbteDesde> <ar:CbteHasta>40</ar:CbteHasta> <ar:CbteFch>20110211</ar:CbteFch> <ar:ImpTotal>549.00</ar:ImpTotal> <ar:ImpTotConc>100.00</ar:ImpTotConc>` </mark> <mark>`No Gravado <ar:ImpNeto>300</ar:ImpNeto>` </mark> <mark>`Gravado.  Igual a la sumatoria de BaseImp del Array de Iva. <ar:ImpOpEx>100.00</ar:ImpOpEx>` </mark> <mark>`Imp Exento`</mark> `<ar:ImpIVA>48</ar:ImpIVA>` <mark></mark> <mark>`Importe total de IVA liquidado. Es igual a la sumatoria de Importe del Array de Iva.`</mark> `<ar:ImpTrib>1</ar:ImpTrib>` <mark></mark> <mark>`Importe total de tributos. Es igual a la sumatoria de Importe del Array de Tributos. <ar:MonId>PES</ar:MonId> <ar:MonCotiz>1</ar:MonCotiz>`</mark> `<ar:CondicionIVAReceptorId>1</ar:CondicionIVAReceptorId>` <mark>`<ar:Tributos>` </mark> <mark>`Detalle de Tributos <ar:Tributo> <ar:Id>2</ar:Id> <ar:Desc>IIBB Pcia Bs AS</ar:Desc> <ar:BaseImp>100</ar:BaseImp> <ar:Alic>1</ar:Alic> <ar:Importe>1</ar:Importe> </ar:Tributo> </ar:Tributos> <ar:Iva>` </mark> <mark>`Detalle IVA Liquidado <ar:AlicIva> <ar:Id>5</ar:Id>` </mark> <mark>`21% IVA <ar:BaseImp>100</ar:BaseImp>` </mark> <mark>`Base Imponible para la Alícuota indicada en Id <ar:Importe>21</ar:Importe>` </mark> <mark>`Imp IVA liquidado según Alícuota y Base Imponible. </ar:AlicIva> <ar:AlicIva> <ar:Id>3</ar:Id>` </mark> <mark>`0% IVA <ar:BaseImp>100</ar:BaseImp>` </mark> <mark>`Base Imponible para la alícuota indicada en Id <ar:Importe>0</ar:Importe>` </mark> <mark>`Imp IVA liquidado según Alícuota y Base Imponible. </ar:AlicIva> <ar:AlicIva> <ar:Id>6</ar:Id>` </mark> <mark>`27% IVA <ar:BaseImp>100</ar:BaseImp>` </mark> <mark>`Base Imponible para la Alícuota indicada en Id <ar:Importe>27</ar:Importe>` </mark> <mark>`Imp IVA liquidado según Alícuota y Base Imponible. </ar:AlicIva> </ar:Iva> <ar:CAEA>21064126523746</ar:CAEA> </ar:FECAEADetRequest> </ar:FeDetReq> </ar:FeCAEARegInfReq> </ar:FECAEARegInformativo>`</mark> 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0187-00.png)


```
   </soapenv:Body>
</soapenv:Envelope>
```

###### **RESPONSE** 

```
<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema">
   <soap:Body>
      <FECAEARegInformativoResponse
xmlns="http://ar.gov.afip.dif.FEV1/">
         <FECAEARegInformativoResult>
            <FeCabResp>
               <Cuit>23000000004</Cuit>
               <PtoVta>9800</PtoVta>
               <CbteTipo>6</CbteTipo>
               <FchProceso>20110314</FchProceso>
               <CantReg>1</CantReg>
               <Resultado>A</Resultado>
               <Reproceso>N</Reproceso>
            </FeCabResp>
            <FeDetResp>
               <FECAEADetResponse>
                  <Concepto>1</Concepto>
                  <DocTipo>80</DocTipo>
                  <DocNro>30000000007</DocNro>
                  <CbteDesde>40</CbteDesde>
                  <CbteHasta>40</CbteHasta>
                  <CbteFch>20110211</CbteFch>
                  <Resultado>A</Resultado>
                  <CAEA>21064126523746</CAEA>
               </FECAEADetResponse>
            </FeDetResp>
         </FECAEARegInformativoResult>
      </FECAEARegInformativoResponse>
   </soap:Body>
</soap:Envelope>
```

#### **Método  para consultar CAEA sin movimiento (FECAEASinMovimientoConsultar)** 

Esta operación permite consultar mediante un CAEA, cuáles fueron los puntos de venta que fueron notificados como sin movimiento. El cliente envía el requerimiento, el cual es atendido por el WS, superadas las validaciones de seguridad se informa el CAEA, puntos de venta identificados como sin movimientos y fecha de proceso. En caso de informar el punto de venta, se informan los datos vinculados a ese punto de venta en particular. 

#### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

`https://wswhomo.afip.gov.ar/wsfev1/service.asmx` <u>?op=</u> `FECAEASinMovimientoConsultar` 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0188-00.png)


#### Mensaje de solicitud 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECAEASinMovimientoConsultar>
       <ar:Auth>
            <ar:Token>string</ar:Token>
            <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
         <ar:CAEA>string</ar:CAEA>
         <ar:PtoVta>int</ar:PtoVta>
      </ar:FECAEASinMovimientoConsultar>
   </soapenv:Body>
</soapenv:Envelope>
```

##### dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign y Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|CAEA|CAEA otorgado, e identificado como “Sin Movimientos”<br>para determinados puntos de venta.|S|
|PtoVta|Punto de venta vinculado al CAEA informado.|S|



#### **Mensaje de respuesta** 

Retorna los puntos de venta vinculados al CAEA ingresado por parámetro donde los mismos estén registrados como sin movimientos. 

```
<soap12:Envelope xmlns:soap="http://www.w3.org/2003/05/soap-
envelope" xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soap12:Header/>
   <soap12:Body>
      <FECAEASinMovimientoConsultarResponse>
         <FECAEASinMovimientoConsultarResult>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0189-00.png)



![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0189-01.png)


<!-- Start of picture text -->
            <ResultGet><br>               <FECAEASinMov><br>                  <CAEA> string </CAEA><br>                  <FchProceso> string </FchProceso><br>                  <PtoVta> int </PtoVta><br>               </FECAEASinMov><br>            </ResultGet><br>            <Errors><br>               <Err><br>                  <Code> int </Code><br>                  <Msg> string </Msg><br>               </Err><br>            </Errors><br>            <Events><br>               <Evt><br>                  <Code> int </Code><br>                  <Msg> string </Msg               </Evt><br>            </Events><br>         </FECAEASinMovimientoConsultarResult><br>      </FECAEASinMovimientoConsultarResponse><br>   </soapenv:Body><br></soapenv:Envelope><br><!-- End of picture text -->

dónde: 

##### **FECAEASinMovimientoResult** 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
||Nodo contenedor del array de elementos correspondientes||
|ResultGet|a él o los puntos de venta identificados como sin<br>movimientos para el CAEA identificado.|S|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



**ResultGet** : contiene la información de los puntos de venta informados 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|CAEA|String (14)|Código de Autorización electrónico anticipado|S|
|FchProceso|String (8)|Fecha de enque se informó cómo sin|S|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0190-00.png)


|||movimiento al CAEA Pto Vta indicados.|
|---|---|---|
|PtoVta|Int (5)|Punto de venta vinculado al CAEA<br>informado.<br>S|



#### **Validaciones y errores** 

Controles aplicados 

|**Campo / Grupo**|**Código de**<br>**error**|**Validación**|
|---|---|---|
|CAEA|10100|No ingreso el CAEA o el formato es inválido.|
|PtoVta|10101|No ingreso el Punto de Venta o el formato es inválido.|
|CAEA|10102|El CAEA informado no se encuentra registrado en las<br>bases de la Administración como sin movimientos.|
|CAEA / PtoVta|10105|El punto de venta ingresado registra comprobantes<br>informados|



#### **Método  para consultar Comprobantes Emitidos y su código (FECompConsultar)** 

Esta operación permite consultar mediante tipo, numero de comprobante y punto de venta los datos de un comprobante ya emitido. Dentro de los datos del comprobante resultante se obtiene el tipo de emisión utilizado para generar el código de autorización. 

##### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

`https://wswhomo.afip.gov.ar/wsfev1/service.asmx` <u>?op=</u> `FECompConsultar` 

#### Mensaje de solicitud 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECompConsultar>
      <ar:Auth>
            <ar:Token>string</ar:Token>
            <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
         <ar:FeCompConsReq>
            <ar:CbteTipo>int</ar:CbteTipo>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0191-00.png)


```
            <ar:CbteNro>long</ar:CbteNro>
            <ar:PtoVta>int</ar:PtoVta>
         </ar:FeCompConsReq>
      </ar:FECompConsultar>
   </soapenv:Body>
</soapenv:Envelope>
```

donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign y Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|FeCompConsReq|Información del comprobante que se desea consultar.|S|
|**Campo**|**Detalle**|**Obligatorio**|
|CbteTipo|Tipo de Comprobante|S|
|CbteNro|Número de comprobante|S|
|PtoVta|Punto de venta|S|



#### **Mensaje de respuesta** 

Retorna los datos del Comprobante coincidente con los parámetros ingresados. 

```
<soap12:Envelope xmlns:soap="http://www.w3.org/2003/05/soap-
envelope" xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soap12:Header/>
   <soap12:Body>
      <FECompConsultarResponse>
         <FECompConsultarResult>
            <ResultGet>
               <Concepto>int</Concepto>
               <DocTipo>int</DocTipo>
               <DocNro>long</DocNro>
               <CbteDesde>long</CbteDesde>
               <CbteHasta>long</CbteHasta>
               <CbteFch>string</CbteFch>
               <ImpTotal>double</ImpTotal>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0192-00.png)


```
               <ImpTotConc>double</ImpTotConc>
               <ImpNeto>double</ImpNeto>
               <ImpOpEx>double</ImpOpEx>
               <ImpTrib>double</ImpTrib>
               <ImpIVA>double</ImpIVA>
               <FchServDesde>string</FchServDesde>
               <FchServHasta>string</FchServHasta>
               <FchVtoPago>string</FchVtoPago>
               <MonId>string</MonId>
               <MonCotiz>double</MonCotiz>
               <CbtesAsoc>
                  <CbteAsoc>
                     <Tipo>int</Tipo>
                     <PtoVta>int</PtoVta>
                     <Nro>long</Nro>
                  </CbteAsoc>
               </CbtesAsoc>
               <Tributos>
                  <Tributo>
                     <Id>int</Id>
                     <Desc>string</Desc>
                     <BaseImp>double</BaseImp>
                     <Alic>double</Alic>
                     <Importe>double</Importe>
                  </Tributo>
               </Tributos>
               <Iva>
                  <AlicIva>
                     <Id>int</Id>
                     <BaseImp>double</BaseImp>
                     <Importe>double</Importe>
                  </AlicIva>
               </Iva>
               <Opcionales>
                  <Opcional>
                     <Id>string</Id>
                     <Valor>string</Valor>
                  </Opcional>
               </Opcionales>
 <Compradores>
                  <Comprador>
                    <DocTipo>int</DocTipo>
                    <DocNro>long</DocNro>
                    <Porcentaje>double</Porcentaje>
                  </Comprador>
               </Compradores>
               <ar:PeriodoAsoc>
                  <ar:FchDesde>string</ar:FchDesde>
                  <ar:FchHasta>string</ar:FchHasta>
               </ar:PeriodoAsoc>
               <Resultado>string</Resultado>
               <CodAutorizacion>string</CodAutorizacion>
               <EmisionTipo>string</EmisionTipo>
               <FchVto>string</FchVto>
               <FchProceso>string</FchProceso>
               <Observaciones>
                  <Obs>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0193-00.png)


```
                     <Code>int</Code>
                     <Msg>string</Msg>
                  </Obs>
               </Observaciones>
               <PtoVta>int</PtoVta>
               <CbteTipo>int</CbteTipo>
            </ResultGet>
            <Errors>
               <Err>
                  <Code>int</Code>
                  <Msg>string</Msg>
               </Err>
            </Errors>
            <Events>
               <Evt>
                  <Code>int</Code>
                  <Msg>string</Msg>
               </Evt>
            </Events>
         </FECompConsultarResult>
      </FECompConsultarResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|FECompConsultarResult|Nodo contenedor correspondiente a él comprobante|S|
||solicitado. Contiene los datos ResultGet, Errors y<br>Events||
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



ResultGet: El objeto resultante informante del resultado del proceso contiene los campos identificados como valores de entrada FECAEDetRequest (request) en el método FECAESolicitar + los siguientes atributos. 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Resultado|Resultado del procesamiento del comprobante|S|
|CodAutorizacion|Código de Autorización|S|
|EmisionTipo|Tipo de emisión, si corresponde a CAE o CAEA|S|
|FchVto|Vencimiento del código de autorización.  Si tipo de emisión es<br>igual a CAE esta es la fecha de vencimiento obtenida cuando<br>se autorizó el comprobante.  Si tipo de emisión es igual a|S|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0194-00.png)


|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
||CAEA esta es la fecha de “vigencia hasta” del CAEA obtenida<br>cuando gestionó el CAEA.||
|FchProceso|Fecha de procesamiento del comprobante|S|
|Observaciones|Observaciones identificadas al momento de generar el<br>comprobante.|N|
|PtoVta|Punto de venta|S|
|CbteTipo|Tipo de Comprobante|S|



#### **Validaciones y errores** 

Controles aplicados 

|**Campo / Grupo**|**Código de error**|Validación|
|---|---|---|
|PtoVta|10200|No ingreso el Punto de Venta o el formato es<br>inválido.|
|CbteTipo|10201|No ingreso el Tipo de Comprobante, o el tipo<br>de comprobante es inválido.|
|PtoVta|10104|El punto de venta ingresado no se encuentra<br>registrado.|
|CbteNro|10202|No ingreso el número de comprobante o el<br>formato es inválido.|



#### **Ejemplo** 

###### **REQUEST** 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FECompConsultar>
      <ar:Auth>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0195-00.png)


```
            <ar:Token>string</ar:Token>
            <ar:Sign>string</ar:Sign>
            <ar:Cuit>33693450239</ar:Cuit>
         </ar:Auth>
         <ar:FeCompConsReq>
            <ar:CbteTipo>1</ar:CbteTipo>
            <ar:CbteNro>1</ar:CbteNro>
            <ar:PtoVta>12</ar:PtoVta>
         </ar:FeCompConsReq>
      </ar:FECompConsultar>
   </soapenv:Body>
</soapenv:Envelope>
```

###### **RESPONSE** 

```
<soap12:Envelope xmlns:soap="http://www.w3.org/2003/05/soap-envelope"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soap12:Header/>
   <soap12:Body>
      <FECompConsultarResponse>
         <FECompConsultarResult>
            <ResultGet>
               <Concepto>1</Concepto>
               <DocTipo>80</DocTipo>
               <DocNro>20111111112</DocNro>
               <CbteDesde>1</CbteDesde>
               <CbteHasta>1</CbteHasta>
               <CbteFch>20100903</CbteFch>
               <ImpTotal>184.05</ImpTotal>
               <ImpTotConc>0</ImpTotConc>
               <ImpNeto>150</ImpNeto>
               <ImpOpEx>0</ImpOpEx>
               <ImpTrib>7.8</ImpTrib>
               <ImpIVA>26.25</ImpIVA>
               <FchServDesde></FchServDesde>
               <FchServHasta></FchServHasta>
               <FchVtoPago></FchVtoPago>
               <MonId>PES</MonId>
               <MonCotiz>1</MonCotiz>
               <Tributos>
                  <Tributo>
                     <Id>99</Id>
                     <Desc>Impuesto Municipal Matanza</Desc>
                     <BaseImp>150</BaseImp>
                     <Alic>5.2</Alic>
                     <Importe>7.8</Importe>
                  </Tributo>
               </Tributos>
               <Iva>
                  <AlicIva>
                     <Id>5</Id>
                     <BaseImp>100</BaseImp>
                     <Importe>21</Importe>
                  </AlicIva>
                  <AlicIva>
                     <Id>4</Id>
                     <BaseImp>50</BaseImp>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0196-00.png)


```
                     <Importe>5.25</Importe>
                  </AlicIva>
</Iva>
               <Resultado>A</Resultado>
               <CodAutorizacion>41124578989845</CodAutorizacion>
               <EmisionTipo>CAE</EmisionTipo>
               <FchVto>20100913</FchVto>
               <FchProceso>20100902</FchProceso>
               <PtoVta>12</PtoVta>
               <CbteTipo>1</CbteTipo>
            </ResultGet>
         </FECompConsultarResult>
      </FECompConsultarResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

#### **Método  para consultar valores referenciales de códigos de países (FEParamGetTiposPaises)** 

Esta operación permite consultar los códigos de países y descripción de los mismos. 

##### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

`https://wswhomo.afip.gov.ar/wsfev1/service.asmx` <u>?op=</u> `FEParamGetTiposPaises` 

#### **Mensaje de solicitud** 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FEParamGetTiposPaises>
         <ar:Auth>
            <ar:Token>string</ar:Token>
            <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
      </ar:FEParamGetTiposPaises>
   </soapenv:Body>
</soapenv:Envelope>
```

donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign , Cuit|S|
|Token|Token devueltopor  el  WSAA|S|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0197-00.png)


|Sign|Sign devuelto  por  el  WSAA|S|
|---|---|---|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



#### Mensaje de respuesta 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
     <FEParamGetTiposPaisesResponse
xmlns="http://ar.gov.afip.dif.FEV1/">
         <FEParamGetTiposPaisesResult>
            <ResultGet>
               <PaisTipo>
                  <Id>int</Id>
                  <Desc>string</Desc>
               </PaisTipo>
               <PaisTipo>
                  <Id>int</Id>
                  <Desc>string</Desc>
               </PaisTipo>
               <PaisTipo>
                  <Id>int</Id>
                  <Desc>string</Desc>
               </PaisTipo>
               <PaisTipo>
                  <Id>int</Id>
                  <Desc>string</Desc>
               </PaisTipo>
           </ResultGet>
         </FEParamGetTiposPaisesResult>
      </FEParamGetTiposPaisesResponse>
   </soap:Body>
</soap:Envelope>
```

##### dónde: 

##### **FEParamGetTiposPaisesResult** : 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|Información sobre los tipos de países aceptados.|N|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



##### **ResultGet:** 

|**Campo**|**Tipo**||**Detalle**|**Obligatorio**|
|---|---|---|---|---|
|Id|Int (3)|Código  de país||S|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0198-00.png)


|Desc<br>String|(250)|Descripción<br>S|
|---|---|---|



#### **Método  para consultar las actividades  (FEParamGetActividades)** 

Esta operación permite consultar los códigos de actividades, sus descripciones y el orden (si es actividad primaria, secundaria, etc) 

##### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

`https://wswhomo.afip.gov.ar/wsfev1/service.asmx` <u>?op=</u> `FEParamGetActividades` 

#### **Mensaje de solicitud** 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FEParamGetActividades>
         <ar:Auth>
            <ar:Token>string</ar:Token>
            <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
      </ar:FEParamGetActividades>
   </soapenv:Body>
</soapenv:Envelope>
```

Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



#### Mensaje de respuesta 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
     <FEParamGetActividadesResponse
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0199-00.png)


|`xmlns="http://ar.gov.afip.dif.FEV1/">`|
|---|
|`<FEParamGetActividadesResult>`<br>`<ResultGet>`<br>`<` `ActividadesTipo>`<br>`<Id>long</Id>`<br>`<Orden>short</Orden>`<br>`<Desc>string</Desc>`<br>`</` `ActividadesTipo>`|
|`<` `ActividadesTipo>`<br>`<Id>long</Id>`<br>`<Orden>short</Orden>`<br>`<Desc>string</Desc>`<br>`</` `ActividadesTipo>`<br>`<` `ActividadesTipo>`<br>`<Id>long</Id>`|
|`<Orden>short</Orden>`<br>`<Desc>string</Desc>`<br>`</` `ActividadesTipo>`<br>`<` `ActividadesTipo>`<br>`<Id>long</Id>`<br>`<Orden>short</Orden>`<br>`<Desc>string</Desc>`<br>`</` `ActividadesTipo>`<br>`</ResultGet>`|
|`</FEParamGetActividadesResult>`<br>`</FEParamGetActividadesResponse>`<br>`</soap:Body>`|
|`</soap:Envelope>`|



##### Dónde: 

##### **FEParamGetTiposPaisesResult** : 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|Información sobre los tipos de actividades que el emisor<br>tiene habilitadas.|N|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



##### **ResultGet:** 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Long|Identificador de Actividad|S|
|Orden|Short(3)|Orden de la Actividad|S|
|Desc|String (180)|Descripción de la Actividad|S|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0200-00.png)


#### **Método  para consultar valores referenciales de los identificadores de la condición frente al IVA del receptor (FEParamGetCondicionIvaReceptor)** 

Esta operación permite consultar los identificadores de la condicion frente al IVA del receptor, su descripción y a la clase de comprobante que corresponde. 

##### **Dirección URL (Homologación)** 

Este servicio se llama desde: 

`https://wswhomo.afip.gov.ar/wsfev1/service.asmx` <u>? op=</u> <u>`FEParamGetCondicionIvaReceptor`</u> 

#### **Mensaje de solicitud** 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.FEV1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FEParamGetCondicionFrenteIvaReceptor>
         <ar:Auth>
            <ar:Token>string</ar:Token>
            <ar:Sign>string</ar:Sign>
            <ar:Cuit>long</ar:Cuit>
         </ar:Auth>
         <ar:ClaseCmp>string</ar:ClaseCmp>
      </ar:FEParamGetCondicionFrenteIvaReceptor>
   </soapenv:Body>
</soapenv:Envelope>
```

donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|
|ClaseCmp|Clase de comprobante. Valores posibles A, ALEY (A con<br>leyenda ‘operación sujeta a retención’), B, C o 49 (Bienes<br>Usados). En caso de no informar el dicho campo, el<br>método lista todas las combinaciones posibles de todas<br>las clases de comprobantes.|N|



#### Mensaje de respuesta 

```
<?xml version="1.0" encoding="utf-8"?>
```


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0201-00.png)


```
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
     <FEParamGetCondicionIvaReceptorResponse
xmlns="http://ar.gov.afip.dif.FEV1/">
         <FEParamGetCondicionIvaReceptorResult>
            <ResultGet>
               <CondicionIvaReceptor>
                  <Id>int</Id>
                  <Desc>string</Desc>
                  <Cmp_Clase>string</Cmp_Clase>
               </CondicionIvaReceptor>
               <CondicionIvaReceptor>
                  <Id>int</Id>
                  <Desc>string</Desc>
                  <Cmp_Clase>string</Cmp_Clase>
               </CondicionIvaReceptor>
               <CondicionIvaReceptor>
                  <Id>int</Id>
                  <Desc>string</Desc>
                  <Cmp_Clase>string</Cmp_Clase>
               </CondicionIvaReceptor>
               <CondicionIvaReceptor>
                  <Id>int</Id>
                  <Desc>string</Desc>
                  <Cmp_Clase>string</Cmp_Clase>
               </CondicionIvaReceptor>
           </ResultGet>
         </FEParamGetCondicionIvaReceptorResult>
      </FEParamGetCondicionIvaReceptorResponse>
   </soap:Body>
</soap:Envelope>
```

##### Dónde: 

##### **FEParamGetCondicionIvaReceptorResult** : 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|CondicionIvaRece<br>ptor|Información sobre la combinación de la condición de iva de<br>receptor y la clase de comprobante permitidas.|N|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



##### **CondicionIvaReceptor:** 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0202-00.png)


|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Int (3)|Identificador de la condicion de IVA del<br>receptor|S|
|Desc|String (250)|Descripción|S|
|Cmp_Clase|String (5)|Clase de comprobante|S|



#### **Validaciones y errores** 

##### **Validaciones que se aplican sobre el objeto <FEParamGetCondicionIvaReceptor>** 

|**Campo/Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|Cmp_Clase|10244|El valor del campo <Cmp_Clase> ingresado para la clase de compro-<br>bante no es valido. La clase de Comprobante es opcional, de ingresar<br>un valor solo puede ser A, B, C, ALEY (A con leyenda ‘operación sujeta<br>a retención’)o 49(Bienes Usados),|



#### **Margen de error mediante (Error Absoluto y Error Relativo)** 

Error Absoluto _eabs_ : Es la diferencia entre el valor medido (calculado) y el valor real 

Error Relativo _erel_ : Es el cociente entre el valor error absoluto y el valor real. 

En ambos casos se tomará el valor absoluto, es decir el signo resultante de la operación no se considerará. 

El criterio de redondeo que utilizamos en este servicio es Round Half Even. 


![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0202-10.png)


#### **Condición Frente al IVA del receptor** 

||**CONDICIÓN FRENTE AL IVA**||
|---|---|---|
||**COMPRO**|**BANTE**|
|||**49 – Comprob.**|
|**Código**|**Descripción**<br>**CLASE**|**de Compra de**<br>**Bienes Usados**|




![](images/documentacion__manuales__manual-desarrollador-ARCA-COMPG.pdf-0203-00.png)


|||**A/**<br>**ALEY***|**B**|**C**|**49**|
|---|---|---|---|---|---|
|1|IVA Responsable Inscripto|X||X||
|4|IVA Sujeto Exento||X|X||
|5|Consumidor Final||X|X|X|
|6|Responsable Monotributo|X||X||
|7|Sujeto No Categorizado||X|X||
|8|Proveedor del Exterior||X|X||
|9|Cliente del Exterior||X|X||
|10|IVA Liberado – Ley N° 19.640||X|X||
|13|Monotributista Social|X||X||
|15|IVA No Alcanzado||X|X||
|16|Monotributo Trabajador<br>Independiente Promovido|X||X||



* ALEY = “A con leyenda ‘operación sujeta a retención’” 

