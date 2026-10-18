package invoices

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/internal/soap"
	"github.com/tOMAS-gen/gen-arca/wsfe"
)

// DefaultFinalConsumerIDThreshold es el monto en pesos desde el cual hay que identificar
// al consumidor final con DNI o CUIT (RG 5700/2025, vigente desde el 29/05/2025).
const DefaultFinalConsumerIDThreshold = 10_000_000

// issuerTTL es cuánto se recuerda el emisor (condición y puntos de venta) antes de
// volver a consultarlo.
const issuerTTL = time.Hour

// Config configura el servicio.
type Config struct {
	Env arca.Environment
	// CUIT emisora: la del certificado.
	CUIT int64
	// HTTPClient opcional para las llamadas a ARCA.
	HTTPClient *http.Client
	// Customers resuelve la condición frente al IVA del emisor (su propia CUIT) y la del
	// receptor en Cancel. Opcional si se da IssuerCategory.
	Customers *customers.Service
	// IssuerCategory fija la condición del emisor sin consultar el padrón. Necesaria en
	// homologación (el padrón de prueba no tiene la CUIT real) o para forzarla.
	IssuerCategory customers.Category
	// FinalConsumerIDThreshold reemplaza DefaultFinalConsumerIDThreshold si no es 0.
	FinalConsumerIDThreshold float64
	// URL del servicio wsfe, para tests.
	URL string
}

// Service emite y consulta comprobantes.
type Service struct {
	fe        *wsfe.Client
	customers *customers.Service
	cuit      int64
	issuerCat customers.Category
	threshold float64
	now       func() time.Time

	mu       sync.Mutex
	issuer   *Issuer
	issuerAt time.Time
}

// New crea el servicio; auth suele ser un *wsaa.Client.
func New(auth arca.TicketProvider, cfg Config) *Service {
	s := &Service{
		fe:        wsfe.New(auth, wsfe.Config{Env: cfg.Env, CUIT: cfg.CUIT, URL: cfg.URL, HTTPClient: cfg.HTTPClient}),
		customers: cfg.Customers, cuit: cfg.CUIT, issuerCat: cfg.IssuerCategory,
		threshold: cfg.FinalConsumerIDThreshold, now: time.Now,
	}
	if s.threshold == 0 {
		s.threshold = DefaultFinalConsumerIDThreshold
	}
	return s
}

// Issuer devuelve el emisor: su condición frente al IVA (IssuerCategory, o la del padrón
// para la CUIT del certificado), las clases que puede emitir y los puntos de venta
// habilitados según ARCA. Se recuerda una hora.
func (s *Service) Issuer(ctx context.Context) (*Issuer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.issuer != nil && s.now().Sub(s.issuerAt) < issuerTTL {
		return s.issuer, nil
	}
	cat := s.issuerCat
	if cat == customers.Unknown {
		if s.customers == nil {
			return nil, errors.New("invoices: falta la condición del emisor: configurar IssuerCategory o Customers")
		}
		c, err := s.customers.ByTaxID(ctx, s.cuit)
		var und *customers.UndeterminedError
		switch {
		case errors.As(err, &und):
			return nil, fmt.Errorf("invoices: la condición frente al IVA del emisor %d es dudosa (%s): fijarla con IssuerCategory", s.cuit, strings.Join(und.Reasons, "; "))
		case errors.Is(err, customers.ErrNotFound):
			return nil, fmt.Errorf("invoices: la CUIT emisora %d no está en el padrón de este ambiente: fijar IssuerCategory (el padrón de homologación solo tiene datos de prueba)", s.cuit)
		case err != nil:
			return nil, fmt.Errorf("invoices: condición del emisor: %w", err)
		}
		cat = c.Tax.Category
	}
	classes, err := classesFor(cat)
	if err != nil {
		return nil, err
	}
	pts, err := s.fe.FEParamGetPtosVenta(ctx)
	if err != nil {
		return nil, fmt.Errorf("invoices: puntos de venta: %w", err)
	}
	iss := &Issuer{CUIT: s.cuit, Category: cat, Classes: classes, PointsOfSale: []PointOfSale{}}
	for _, p := range pts {
		iss.PointsOfSale = append(iss.PointsOfSale, PointOfSale{Number: p.Nro, Blocked: p.Bloqueado == "S", Kind: p.EmisionTipo})
	}
	s.issuer, s.issuerAt = iss, s.now()
	return iss, nil
}

// prepared es un comprobante validado y calculado, listo para enviar.
type prepared struct {
	class  Class
	kind   Kind
	code   int
	pos    int
	date   time.Time
	totals Totals
	det    wsfe.DetRequest
}

func (s *Service) prepare(ctx context.Context, inv *Invoice) (*prepared, error) {
	iss, err := s.Issuer(ctx)
	if err != nil {
		return nil, err
	}
	class, err := classFor(iss, inv.Customer)
	if err != nil {
		return nil, &ValidationError{Problems: []string{err.Error()}}
	}
	now := s.now().In(arca.ART)
	date := inv.Date
	if date.IsZero() {
		date = now
	}
	a, problems := calc(inv, class)
	warnings, more := validate(inv, iss, class, a, date, now, s.threshold)
	if problems = append(problems, more...); len(problems) > 0 {
		return nil, &ValidationError{Problems: problems}
	}
	code := typeCode(class, inv.Kind)
	return &prepared{
		class: class, kind: inv.Kind, code: code, pos: inv.PointOfSale, date: date,
		totals: a.totals(code, warnings), det: s.detail(inv, a, date),
	}, nil
}

// detail traduce el comprobante calculado a los campos de ARCA.
func (s *Service) detail(inv *Invoice, a *amounts, date time.Time) wsfe.DetRequest {
	c := inv.Customer
	det := wsfe.DetRequest{
		Concepto: int(inv.Concept) + 1, DocTipo: c.TaxID.DocType(), DocNro: c.TaxID.Number, CbteFch: wsfe.Date(date),
		ImpTotal: amount(a.total), ImpTotConc: amount(a.notTaxed), ImpNeto: amount(a.net),
		ImpOpEx: amount(a.exempt), ImpTrib: amount(a.taxes), ImpIVA: amount(a.vat),
		MonId: "PES", MonCotiz: 1, CondicionIVAReceptorId: c.Tax.Category.Code(),
		Iva: a.iva(), Tributos: a.tributos(),
	}
	if det.DocTipo == 99 {
		det.DocNro = 0
	}
	if inv.Concept != Products && inv.Service != nil {
		det.FchServDesde, det.FchServHasta, det.FchVtoPago = wsfe.Date(inv.Service.From), wsfe.Date(inv.Service.To), wsfe.Date(inv.Service.DueDate)
	}
	if r := inv.Related; r != nil {
		det.CbtesAsoc = wsfe.CbtesAsoc{{Tipo: typeCode(r.Class, r.Kind), PtoVta: r.PointOfSale, Nro: r.Number, Cuit: s.cuit, CbteFch: wsfe.Date(r.Date)}}
	}
	return det
}

// Preview calcula y valida el comprobante sin emitirlo: clase, código, subtotal, IVA por
// alícuota, total y avisos. Solo llama a ARCA la primera vez, para conocer al emisor.
// Devuelve *ValidationError si ARCA lo rechazaría.
func (s *Service) Preview(ctx context.Context, inv Invoice) (*Totals, error) {
	p, err := s.prepare(ctx, &inv)
	if err != nil {
		return nil, err
	}
	t := p.totals
	return &t, nil
}

// NextNumber es el próximo número a emitir para el punto de venta, la clase y el tipo:
// el último autorizado por ARCA más uno.
func (s *Service) NextNumber(ctx context.Context, pos int, class Class, kind Kind) (int64, error) {
	code := typeCode(class, kind)
	if code == 0 {
		return 0, fmt.Errorf("invoices: clase %q o tipo %v inválidos", class, kind)
	}
	u, err := s.fe.FECompUltimoAutorizado(ctx, pos, code)
	if err != nil {
		return 0, fmt.Errorf("invoices: último autorizado: %w", err)
	}
	return u.CbteNro + 1, nil
}

// Issue valida, numera y emite el comprobante, y devuelve el CAE. Errores:
// *ValidationError (no se envió), *RejectedError (ARCA lo rechazó), o el error de
// conexión si no se pudo confirmar la emisión y tampoco recuperarla.
func (s *Service) Issue(ctx context.Context, inv Invoice) (*Issued, error) {
	p, err := s.prepare(ctx, &inv)
	if err != nil {
		return nil, err
	}
	if r := inv.Related; r != nil && r.Date.IsZero() {
		rel, err := s.Get(ctx, *r)
		if err != nil {
			return nil, fmt.Errorf("invoices: comprobante asociado %s: %w", r, err)
		}
		p.det.CbtesAsoc[0].CbteFch = wsfe.Date(rel.Date)
	}
	return s.send(ctx, p, inv.Customer.TaxID)
}

// send numera, emite y traduce la respuesta. Si el envío no se pudo confirmar (timeout),
// busca el comprobante en ARCA antes de dar error.
func (s *Service) send(ctx context.Context, p *prepared, taxID customers.TaxID) (*Issued, error) {
	n, err := s.NextNumber(ctx, p.pos, p.class, p.kind)
	if err != nil {
		return nil, err
	}
	p.det.CbteDesde, p.det.CbteHasta = n, n
	ref := Ref{Class: p.class, Kind: p.kind, PointOfSale: p.pos, Number: n, Date: day(p.date)}
	resp, err := s.fe.FECAESolicitar(ctx, wsfe.CAERequest{
		FeCabReq: wsfe.CabRequest{PtoVta: p.pos, CbteTipo: p.code},
		FeDetReq: []wsfe.DetRequest{p.det},
	})
	if err != nil {
		var we *wsfe.Error
		if errors.As(err, &we) {
			return nil, &RejectedError{Ref: ref, Errors: we.Errors}
		}
		var f *soap.Fault
		if errors.As(err, &f) {
			return nil, err
		}
		// No se sabe si ARCA lo recibió: buscarlo para no saltar el número al reintentar.
		if got, gerr := s.fe.FECompConsultar(ctx, p.code, p.pos, n); gerr == nil && got.DocNro == p.det.DocNro && got.ImpTotal == p.det.ImpTotal {
			out := s.issued(got, ref)
			out.Recovered = true
			out.Totals.Warnings = p.totals.Warnings
			return out, nil
		}
		return nil, fmt.Errorf("invoices: no se pudo confirmar la emisión de %s: %w; verificar con Get antes de reintentar", ref, err)
	}
	if len(resp.FeDetResp) == 0 {
		return nil, fmt.Errorf("invoices: ARCA respondió sin detalle para %s (resultado %q)", ref, resp.FeCabResp.Resultado)
	}
	d := resp.FeDetResp[0]
	if !resp.Approved() || d.Resultado != "A" || d.CAE == "" {
		return nil, &RejectedError{Ref: ref, Observations: d.Observaciones}
	}
	if fch, err := wsfe.ParseDate(d.CbteFch); err == nil && !fch.IsZero() {
		ref.Date = fch
	}
	exp, _ := wsfe.ParseDate(d.CAEFchVto)
	out := &Issued{Ref: ref, CAE: d.CAE, CAEExpires: exp, Date: ref.Date, Totals: p.totals, Customer: taxID}
	for _, o := range d.Observaciones {
		out.Notes = append(out.Notes, Note{Code: o.Code, Text: o.Msg})
	}
	return out, nil
}

// Get consulta un comprobante emitido: CAE, fecha, totales y receptor. También sirve
// para recuperar un CAE tras un timeout. ErrNotFound si ARCA no lo tiene.
func (s *Service) Get(ctx context.Context, ref Ref) (*Issued, error) {
	c, err := s.fetch(ctx, ref)
	if err != nil {
		return nil, err
	}
	return s.issued(c, ref), nil
}

func (s *Service) fetch(ctx context.Context, ref Ref) (*wsfe.Comprobante, error) {
	code := typeCode(ref.Class, ref.Kind)
	if code == 0 {
		return nil, fmt.Errorf("invoices: clase %q o tipo %v inválidos", ref.Class, ref.Kind)
	}
	c, err := s.fe.FECompConsultar(ctx, code, ref.PointOfSale, ref.Number)
	if err != nil {
		var we *wsfe.Error
		if errors.Is(err, wsfe.ErrNoData) || (errors.As(err, &we) && we.Has(602)) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return c, nil
}

// issued arma un Issued con lo que ARCA tiene guardado del comprobante.
func (s *Service) issued(c *wsfe.Comprobante, ref Ref) *Issued {
	date, _ := wsfe.ParseDate(c.CbteFch)
	exp, _ := wsfe.ParseDate(c.FchVto)
	if c.PtoVta != 0 {
		ref.PointOfSale = c.PtoVta
	}
	if c.CbteDesde != 0 {
		ref.Number = c.CbteDesde
	}
	ref.Date = date
	t := Totals{
		Class: ref.Class, Type: c.CbteTipo, Subtotal: float64(c.ImpNeto), VAT: float64(c.ImpIVA), NotTaxed: float64(c.ImpTotConc),
		Exempt: float64(c.ImpOpEx), OtherTaxes: float64(c.ImpTrib), Total: float64(c.ImpTotal),
	}
	if t.Type == 0 {
		t.Type = typeCode(ref.Class, ref.Kind)
	}
	for _, l := range c.Iva {
		r, _ := vatRate(l.Id)
		t.VATByRate = append(t.VATByRate, VATLine{Rate: r, Base: float64(l.BaseImp), Amount: float64(l.Importe)})
	}
	if ref.Class == ClassB {
		t.VATContained = t.VAT
	}
	out := &Issued{
		Ref: ref, CAE: c.CodAutorizacion, CAEExpires: exp, Date: date, Totals: t,
		Customer: customers.TaxID{Type: idTypeOf(c.DocTipo), Number: c.DocNro},
	}
	for _, o := range c.Observaciones {
		out.Notes = append(out.Notes, Note{Code: o.Code, Text: o.Msg})
	}
	return out
}

// Cancel anula un comprobante emitiendo la nota de crédito espejo: mismos importes, IVA,
// tributos y receptor, asociada al original. Solo facturas y notas de débito. Necesita
// la condición frente al IVA del receptor: la que guardó ARCA, la del padrón si el
// receptor tiene CUIT/CUIL, o consumidor final si estaba sin identificar; si no se puede
// saber, devuelve *ValidationError y hay que emitir la nota con Issue.
func (s *Service) Cancel(ctx context.Context, ref Ref) (*Issued, error) {
	if ref.Kind == CreditNote {
		return nil, &ValidationError{Problems: []string{"una nota de crédito no se anula con otra nota de crédito: emitir una nota de débito con Issue"}}
	}
	c, err := s.fetch(ctx, ref)
	if err != nil {
		return nil, err
	}
	cond, err := s.receiverCondition(ctx, c, ref.Class)
	if err != nil {
		return nil, err
	}
	original := s.issued(c, ref)
	now := s.now().In(arca.ART)
	det := c.DetRequest
	det.CondicionIVAReceptorId = cond
	det.CbteFch = wsfe.Date(now)
	det.CbtesAsoc = wsfe.CbtesAsoc{{Tipo: original.Totals.Type, PtoVta: original.Ref.PointOfSale, Nro: original.Ref.Number, Cuit: s.cuit, CbteFch: c.CbteFch}}
	det.Opcionales, det.Compradores, det.Actividades, det.PeriodoAsoc = nil, nil, nil, nil
	code := typeCode(ref.Class, CreditNote)
	totals := original.Totals
	totals.Type = code
	p := &prepared{class: ref.Class, kind: CreditNote, code: code, pos: original.Ref.PointOfSale, date: now, totals: totals, det: det}
	return s.send(ctx, p, original.Customer)
}

// receiverCondition decide la condición frente al IVA del receptor de un comprobante
// consultado, sin adivinar.
func (s *Service) receiverCondition(ctx context.Context, c *wsfe.Comprobante, class Class) (int, error) {
	if c.CondicionIVAReceptorId > 0 {
		return c.CondicionIVAReceptorId, nil
	}
	switch c.DocTipo {
	case 80, 86, 87:
		if s.customers != nil {
			cust, err := s.customers.ByTaxID(ctx, c.DocNro)
			var und *customers.UndeterminedError
			switch {
			case errors.As(err, &und):
				return 0, &ValidationError{Problems: []string{fmt.Sprintf("la condición frente al IVA del receptor %d es dudosa (%s): emitir la nota de crédito con Issue indicando el Customer", c.DocNro, strings.Join(und.Reasons, "; "))}}
			case err != nil:
				return 0, err
			}
			return cust.Tax.Category.Code(), nil
		}
	case 99:
		if class != ClassA {
			return customers.FinalConsumer.Code(), nil
		}
	}
	return 0, &ValidationError{Problems: []string{"ARCA no informa la condición frente al IVA del receptor del comprobante original y no se puede deducir: emitir la nota de crédito con Issue indicando el Customer"}}
}
