package wsfe

// Códigos de error de wsfev1 que conviene reconocer (manual, «Tratamiento de errores» y
// validaciones de FECAESolicitar). Error.Has(code) los busca en la respuesta.
const (
	// Infraestructura: no es un rechazo del comprobante. 500/501 son ambiguos (el pedido
	// pudo procesarse); 502 «transacción activa» significa que no se procesó.
	CodeInternalError     = 500
	CodeDatabaseError     = 501
	CodeActiveTransaction = 502
	// Credenciales.
	CodeInvalidToken                  = 600 // token y firma no se corresponden
	CodeCUITNotInToken                = 601 // CUIT representada no incluida en el token
	CodeNoData                        = 602 // no existen datos (consulta sin resultados)
	CodePointOfSaleBad                = 1005
	CodeRecordCountBad                = 10002 // CantReg no coincide
	CodeClassARequiresCUIT            = 10013
	CodeFinalConsumerMustBeIdentified = 10015
	CodeNumberNotNext                 = 10016 // CbteDesde debe ser el último autorizado + 1
	CodeIvaOnlyZeroRate               = 10018
	CodeIvaRateRepeated               = 10022
	CodeIvaTotalMismatch              = 10023
	CodeTributosWithoutAmount         = 10024
	CodeRelatedClassMismatch          = 10040
	CodeTotalMismatch                 = 10048
	CodeIvaNotAllowedInC              = 10071
	CodeNoteRequiresRelated           = 10197
	CodeInvoiceHasPeriod              = 10198
	CodeMonotaxCreditNote             = 10217 // observación: leyenda del crédito fiscal (factura A a monotributista)
	CodeReceiverConditionMismatch     = 10243
	CodeReceiverConditionRequired     = 10246
)

// Transient indica un error de infraestructura de ARCA (500, 501, 502): no es un rechazo
// del comprobante y vale la pena reintentar más tarde. Con 502 el pedido no se procesó;
// con 500/501 no se sabe (ver invoices: recuperación con FECompConsultar).
func (e *Error) Transient() bool {
	return e.Has(CodeInternalError) || e.Has(CodeDatabaseError) || e.Has(CodeActiveTransaction)
}

// AuthFailure indica un problema de credenciales (600, 601): el ticket no sirve o la CUIT
// representada no está delegada. Tampoco es un rechazo del comprobante.
func (e *Error) AuthFailure() bool {
	return e.Has(CodeInvalidToken) || e.Has(CodeCUITNotInToken)
}

// NoData indica que la consulta no tiene resultados (602).
func (e *Error) NoData() bool { return e.Has(CodeNoData) }
