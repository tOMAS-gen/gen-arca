package invoices

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
	"github.com/tOMAS-gen/gen-arca/wsfe"
)

// DefaultFinalConsumerIDThreshold es el monto en pesos desde el cual hay que identificar
// al consumidor final con DNI o CUIT (RG 5700/2025, vigente desde el 29/05/2025).
const DefaultFinalConsumerIDThreshold = 10_000_000

// issuerTTL es cuánto se recuerda el emisor (condición y puntos de venta) antes de
// volver a consultarlo.
const issuerTTL = time.Hour

// Recuperación tras un envío sin respuesta: se consulta el comprobante hasta tres veces
// (enseguida, a los 2 s y a los 5 s más), cada una con su propio plazo, sin depender del
// contexto del que llamó (que pudo ser lo que venció).
var (
	recoveryWaits   = []time.Duration{0, 2 * time.Second, 5 * time.Second}
	recoveryTimeout = 20 * time.Second
	busyWait        = 2 * time.Second // espera antes de reenviar tras un 502 «transacción activa»
)

// Config configura el servicio.
type Config struct {
	Env arca.Environment
	// CUIT emisora: la del certificado, o la representada.
	CUIT int64
	// Timeout es el plazo de cada llamada a ARCA; 0 = 30 s. La librería arma su propio
	// cliente HTTP (TLS verificado, proxy del entorno): no acepta uno de afuera.
	Timeout time.Duration
	// Customers resuelve la condición frente al IVA del emisor (su propia CUIT) y la del
	// receptor en Cancel. Opcional si se da IssuerCategory.
	Customers *customers.Service
	// IssuerCategory fija la condición del emisor sin consultar el padrón. Necesaria en
	// homologación (el padrón de prueba no tiene la CUIT real) o para forzarla.
	IssuerCategory customers.Category
	// FinalConsumerIDThreshold reemplaza DefaultFinalConsumerIDThreshold si no es 0.
	FinalConsumerIDThreshold float64
	// OnEvents recibe los avisos que ARCA agrega a las respuestas de wsfe (mantenimientos,
	// cambios normativos). Opcional; ver wsfe.Config.OnEvents.
	OnEvents func(op string, events []wsfe.Message)
	// TestHook es de uso interno de la librería (sus tests): el tipo es de un paquete
	// interno, así que desde afuera del módulo solo puede quedar en nil. La dirección del
	// servicio es fija y sale de Env.
	TestHook *testhook.Hook
}

// Service emite y consulta comprobantes. Es seguro para uso concurrente: las emisiones
// de un mismo punto de venta y tipo se numeran de a una.
type Service struct {
	fe        *wsfe.Client
	customers *customers.Service
	cuit      int64
	issuerCat customers.Category
	threshold float64
	now       func() time.Time
	sleep     func(ctx context.Context, d time.Duration) error

	mu        sync.Mutex // protege issuer, issuerAt e issuerGen; no se mantiene durante la red
	issuer    *Issuer
	issuerAt  time.Time
	issuerGen uint64 // sube con cada RefreshIssuer: una lectura de antes no pisa la caché

	seqMu sync.Mutex
	seq   map[[2]int]chan struct{} // (punto de venta, tipo) → semáforo de numeración
}

// New crea el servicio; auth suele ser un *wsaa.Client.
func New(auth arca.TicketProvider, cfg Config) *Service {
	s := &Service{
		fe:        wsfe.New(auth, wsfe.Config{Env: cfg.Env, CUIT: cfg.CUIT, Timeout: cfg.Timeout, TestHook: cfg.TestHook, OnEvents: cfg.OnEvents}),
		customers: cfg.Customers, cuit: cfg.CUIT, issuerCat: cfg.IssuerCategory,
		threshold: cfg.FinalConsumerIDThreshold, now: time.Now, sleep: sleepCtx,
		seq: map[[2]int]chan struct{}{},
	}
	if s.threshold == 0 {
		s.threshold = DefaultFinalConsumerIDThreshold
	}
	return s
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Issuer devuelve el emisor: su condición frente al IVA (IssuerCategory, o la del padrón
// para la CUIT emisora), las clases que puede emitir y los puntos de venta habilitados
// según ARCA. Se recuerda una hora; RefreshIssuer lo vuelve a leer antes.
func (s *Service) Issuer(ctx context.Context) (*Issuer, error) {
	s.mu.Lock()
	cached, at, gen := s.issuer, s.issuerAt, s.issuerGen
	s.mu.Unlock()
	if cached != nil && s.now().Sub(at) < issuerTTL {
		return cached, nil
	}
	iss, err := s.loadIssuer(ctx)
	if err != nil {
		return nil, err
	}
	s.store(iss, gen)
	return iss, nil
}

// store guarda el emisor leído si desde que empezó la lectura no hubo un RefreshIssuer;
// si lo hubo, la lectura es vieja y la caché queda con lo del refresh.
func (s *Service) store(iss *Issuer, gen uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.issuerGen == gen {
		s.issuer, s.issuerAt = iss, s.now()
	}
}

// loadIssuer lee el emisor y sus puntos de venta en ARCA (y en el padrón), sin caché.
func (s *Service) loadIssuer(ctx context.Context) (*Issuer, error) {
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
		iss.PointsOfSale = append(iss.PointsOfSale, pointOfSale(p))
	}
	return iss, nil
}

// prepared es un comprobante validado y calculado, listo para enviar.
type prepared struct {
	class   Class
	kind    Kind
	concept Concept
	code    int
	pos     int
	date    time.Time // día calendario en hora argentina
	totals  Totals
	det     wsfe.DetRequest
}

func (s *Service) prepare(ctx context.Context, inv *Invoice) (*prepared, error) {
	iss, err := s.Issuer(ctx)
	if err != nil {
		return nil, err
	}
	class, err := classOf(iss, inv)
	if err != nil {
		return nil, &ValidationError{Problems: []string{err.Error()}}
	}
	now := s.now().In(arca.ART)
	date := day(now)
	if !inv.Date.IsZero() {
		date = day(inv.Date)
	}
	a, problems := calc(inv, class)
	warnings, more := validate(inv, iss, class, a, date, now, s.threshold)
	if problems = append(problems, more...); len(problems) > 0 {
		return nil, &ValidationError{Problems: problems}
	}
	code := typeCode(class, inv.Kind)
	return &prepared{
		class: class, kind: inv.Kind, concept: inv.Concept, code: code, pos: inv.PointOfSale, date: date,
		totals: a.totals(code, warnings), det: s.detail(inv, a, date),
	}, nil
}

// dateOf formatea el día calendario argentino de t para ARCA; cero da "".
func dateOf(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return wsfe.Date(day(t))
}

// detail traduce el comprobante calculado a los campos de ARCA. Las fechas van siempre
// como día calendario en hora argentina, sea cual sea la zona en que vinieron.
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
		det.FchServDesde, det.FchServHasta, det.FchVtoPago = dateOf(inv.Service.From), dateOf(inv.Service.To), dateOf(inv.Service.DueDate)
	}
	if r := inv.Related; r != nil {
		det.CbtesAsoc = wsfe.CbtesAsoc{{Tipo: typeCode(r.Class, r.Kind), PtoVta: r.PointOfSale, Nro: r.Number, Cuit: s.cuit, CbteFch: dateOf(r.Date)}}
	}
	if p := inv.RelatedPeriod; p != nil {
		det.PeriodoAsoc = &wsfe.PeriodoAsoc{FchDesde: dateOf(p.From), FchHasta: dateOf(p.To)}
	}
	if inv.Activity != 0 {
		det.Actividades = wsfe.Actividades{{Id: inv.Activity}}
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
// *ValidationError (no se envió), *RejectedError (ARCA lo rechazó), *UnconfirmedError
// (se envió y no se pudo saber qué pasó: ver Resolve), o el error de ARCA, WSAA o red.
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
	return s.send(ctx, p, inv.Customer.TaxID, 0)
}

// Retry vuelve a emitir una emisión sin confirmar con el MISMO número: si el pedido
// original entró en ARCA (aunque sea tarde), ARCA rechaza el reenvío y se devuelve el
// original (Recovered); si no entró, se emite con ese número. Así reemitir no duplica.
// inv tiene que ser el mismo comprobante (mismo punto de venta y tipo). Devuelve
// *NumberTakenError si el número lo ocupa otro comprobante.
func (s *Service) Retry(ctx context.Context, u *UnconfirmedError, inv Invoice) (*Issued, error) {
	if err := u.validate(); err != nil {
		return nil, err
	}
	if inv.Date.IsZero() && !u.Ref.Date.IsZero() {
		inv.Date = u.Ref.Date
	}
	p, err := s.prepare(ctx, &inv)
	if err != nil {
		return nil, err
	}
	if p.pos != u.Ref.PointOfSale || p.code != typeCode(u.Ref.Class, u.Ref.Kind) {
		return nil, &ValidationError{Problems: []string{fmt.Sprintf("el comprobante no corresponde a %s (punto de venta o tipo distintos)", u.Ref)}}
	}
	if r := inv.Related; r != nil && r.Date.IsZero() {
		rel, err := s.Get(ctx, *r)
		if err != nil {
			return nil, fmt.Errorf("invoices: comprobante asociado %s: %w", r, err)
		}
		p.det.CbtesAsoc[0].CbteFch = wsfe.Date(rel.Date)
	}
	return s.send(ctx, p, inv.Customer.TaxID, u.Ref.Number)
}

// seqLock toma el lock de numeración de un punto de venta y tipo: dos emisiones del
// mismo par piden el número y envían de a una, así no chocan (10016). Espera como mucho
// lo que permite ctx. Devuelve la función que lo libera.
func (s *Service) seqLock(ctx context.Context, pos, code int) (func(), error) {
	s.seqMu.Lock()
	k := [2]int{pos, code}
	sem, ok := s.seq[k]
	if !ok {
		sem = make(chan struct{}, 1)
		s.seq[k] = sem
	}
	s.seqMu.Unlock()
	select {
	case sem <- struct{}{}:
		return func() { <-sem }, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("invoices: esperando para numerar en el punto de venta %d: %w", pos, ctx.Err())
	}
}

// send numera, emite y traduce la respuesta. Con fixed ≠ 0 usa ese número y nunca
// renumera (Retry). Qué hace con cada problema:
//   - 10016 (otro proceso emitió entre medio) o número ocupado: vuelve a numerar y reenvía
//     una vez (con fixed, averigua si el número es el nuestro);
//   - 502 (ARCA ocupado): espera 2 s, mira si el pedido entró igual y, si no, reenvía una vez;
//   - 500/501, red o timeout (no se sabe si ARCA lo recibió): busca el comprobante en ARCA
//     (recover) y, si no está, devuelve *UnconfirmedError sin saltar el número;
//   - un Fault de servidor (puede llegar después de procesar): como 500, a la recuperación;
//   - 600/601, un Fault de cliente o un ticket que no se pudo obtener: el error tal cual;
//   - cualquier otro Errors u Observaciones: *RejectedError.
//
// Regla: nunca se renumera ni se reenvía sin antes mirar si un envío dudoso anterior
// (502) quedó registrado.
func (s *Service) send(ctx context.Context, p *prepared, taxID customers.TaxID, fixed int64) (*Issued, error) {
	unlock, err := s.seqLock(ctx, p.pos, p.code)
	if err != nil {
		return nil, err
	}
	defer unlock()
	var renumbered, waited bool
	var pending []matchSpec // envíos con 502: pudieron entrar
	// settled mira los envíos dudosos: si alguno quedó registrado, ese es el resultado.
	settled := func() (*Issued, error, bool) {
		for _, m := range pending {
			got, oc, _ := s.recoverWith(ctx, m, []time.Duration{0})
			ref := Ref{Class: p.class, Kind: p.kind, PointOfSale: p.pos, Number: m.number, Date: p.date}
			switch oc {
			case recovered:
				out := s.issued(got, ref)
				out.Recovered, out.Totals.Warnings = true, p.totals.Warnings
				return out, nil, true
			case recoveredRejected:
				return nil, &RejectedError{Ref: ref, Observations: got.Observaciones}, true
			}
		}
		return nil, nil, false
	}
	// numberNotNext resuelve un 10016 o un número ocupado. continue=true: renumerar y reenviar.
	numberNotNext := func(n int64, ref Ref, rejected error) (*Issued, error, bool) {
		if out, err, ok := settled(); ok {
			return out, err, false
		}
		if fixed != 0 {
			got, oc, rerr := s.recoverWith(ctx, p.match(n), []time.Duration{0})
			switch oc {
			case recovered:
				out := s.issued(got, ref)
				out.Recovered, out.Totals.Warnings = true, p.totals.Warnings
				return out, nil, false
			case recoveredRejected:
				return nil, &RejectedError{Ref: ref, Observations: got.Observaciones}, false
			case numberTaken:
				return nil, &NumberTakenError{Ref: ref, Found: s.issued(got, ref)}, false
			case unknown:
				return nil, fmt.Errorf("invoices: no se pudo consultar %s: %w", ref, rerr), false
			}
			return nil, rejected, false
		}
		if !renumbered {
			renumbered = true // otro proceso emitió entre nuestro NextNumber y el envío
			return nil, nil, true
		}
		// Sigue 10016 con el número correcto: es la fecha. ARCA exige que no sea anterior
		// a la del último comprobante (que puede estar en el futuro).
		if err := s.checkDateAfterLast(ctx, p, n, true); err != nil {
			return nil, err, false
		}
		return nil, rejected, false
	}
	n := fixed
	for {
		if fixed == 0 {
			var err error
			if n, err = s.NextNumber(ctx, p.pos, p.class, p.kind); err != nil {
				return nil, err
			}
			if err := s.checkDateAfterLast(ctx, p, n, false); err != nil {
				return nil, err
			}
		}
		p.det.CbteDesde, p.det.CbteHasta = n, n
		ref := Ref{Class: p.class, Kind: p.kind, PointOfSale: p.pos, Number: n, Date: p.date}
		resp, err := s.fe.FECAESolicitar(ctx, wsfe.CAERequest{
			FeCabReq: wsfe.CabRequest{PtoVta: p.pos, CbteTipo: p.code},
			FeDetReq: []wsfe.DetRequest{p.det},
		})
		if err != nil {
			var we *wsfe.Error
			var f *arca.Fault
			switch {
			case errors.Is(err, wsfe.ErrAuth):
				return nil, err // el ticket falló antes de enviar: no se mandó nada
			case errors.As(err, &f) && isClientFault(f):
				return nil, err // pedido mal formado: ARCA no lo procesó
			case errors.As(err, &we) && we.AuthFailure():
				return nil, fmt.Errorf("invoices: credenciales rechazadas al emitir %s: %w", ref, err)
			case errors.As(err, &we) && we.Has(wsfe.CodeNumberNotNext):
				// ARCA manda el 10016 de número salteado en Errors (visto en homologación).
				out, rerr, again := numberNotNext(n, ref, &RejectedError{Ref: ref, Errors: we.Errors, Events: we.Events})
				if again {
					continue
				}
				return out, rerr
			case errors.As(err, &we) && we.Has(wsfe.CodeActiveTransaction):
				if waited {
					return nil, fmt.Errorf("invoices: ARCA ocupado (transacción activa) al emitir %s, reintentar más tarde: %w", ref, err)
				}
				waited = true
				pending = append(pending, p.match(n))
				if err := s.sleep(ctx, busyWait); err != nil {
					return nil, err
				}
				if out, rerr, ok := settled(); ok {
					return out, rerr
				}
				continue
			case errors.As(err, &we) && !we.Transient():
				return nil, &RejectedError{Ref: ref, Errors: we.Errors, Events: we.Events}
			}
			// Red, timeout, respuesta ilegible o error interno de ARCA: no se sabe si lo recibió.
			got, oc, rerr := s.recover(ctx, true, p.match(n))
			switch oc {
			case recovered:
				out := s.issued(got, ref)
				out.Recovered = true
				out.Totals.Warnings = p.totals.Warnings
				return out, nil
			case recoveredRejected:
				return nil, &RejectedError{Ref: ref, Observations: got.Observaciones}
			case numberTaken:
				out, nerr, again := numberNotNext(n, ref, &NumberTakenError{Ref: ref, Found: s.issued(got, ref)})
				if again {
					continue
				}
				if out != nil || nerr != nil {
					return out, nerr
				}
			}
			return nil, &UnconfirmedError{Ref: ref, Customer: taxID, Total: p.totals.Total, Concept: p.concept, Checked: rerr == nil, Err: errors.Join(err, rerr)}
		}
		if len(resp.FeDetResp) == 0 {
			return nil, fmt.Errorf("invoices: ARCA respondió sin detalle para %s (resultado %q)", ref, resp.FeCabResp.Resultado)
		}
		d := resp.FeDetResp[0]
		if !resp.Approved() || d.Resultado != "A" || d.CAE == "" {
			rej := &RejectedError{Ref: ref, Observations: d.Observaciones, Events: resp.Events}
			if hasCode(d.Observaciones, wsfe.CodeNumberNotNext) {
				out, rerr, again := numberNotNext(n, ref, rej)
				if again {
					continue
				}
				return out, rerr
			}
			return nil, rej
		}
		if fch, err := wsfe.ParseDate(d.CbteFch); err == nil && !fch.IsZero() {
			ref.Date = fch
		}
		exp, _ := wsfe.ParseDate(d.CAEFchVto)
		out := &Issued{Ref: ref, CAE: d.CAE, CAEExpires: exp, Date: ref.Date, Totals: p.totals, Customer: taxID, IssuerCUIT: s.cuit}
		for _, o := range d.Observaciones {
			out.Notes = append(out.Notes, Note{Code: o.Code, Text: o.Msg})
		}
		return out, nil
	}
}

// isClientFault: faultcode «Client» (SOAP 1.1) o «Sender» (1.2): el pedido estaba mal y
// no se procesó. Los de servidor pueden llegar después de procesar.
func isClientFault(f *arca.Fault) bool {
	c := strings.ToLower(f.Code)
	return strings.HasSuffix(c, "client") || strings.HasSuffix(c, "sender")
}

func hasCode(msgs []wsfe.Message, code int) bool {
	for _, m := range msgs {
		if m.Code == code {
			return true
		}
	}
	return false
}

// checkDateAfterLast: ARCA rechaza (10016) una fecha anterior a la del último comprobante
// del punto de venta y tipo, aunque esa fecha esté en el futuro. Para no consultar en
// cada emisión, solo se mira cuando la fecha está en el pasado o cuando ARCA ya
// respondió 10016 con el número correcto (force).
func (s *Service) checkDateAfterLast(ctx context.Context, p *prepared, n int64, force bool) error {
	if n <= 1 || (!force && !p.date.Before(day(s.now()))) {
		return nil
	}
	prev, err := s.fe.FECompConsultar(ctx, p.code, p.pos, n-1)
	if err != nil {
		var we *wsfe.Error
		if errors.Is(err, wsfe.ErrNoData) || (errors.As(err, &we) && we.NoData()) {
			return nil
		}
		return fmt.Errorf("invoices: último comprobante emitido: %w", err)
	}
	if last, err := wsfe.ParseDate(prev.CbteFch); err == nil && !last.IsZero() && p.date.Before(day(last)) {
		return &ValidationError{Problems: []string{fmt.Sprintf("la fecha %s es anterior a la del último comprobante emitido en el punto de venta %d (%s); ARCA exige fechas no decrecientes: usar esa fecha o una posterior", p.date.Format(time.DateOnly), p.pos, day(last).Format(time.DateOnly))}}
	}
	return nil
}

// matchSpec identifica un comprobante enviado para reconocerlo al consultarlo.
type matchSpec struct {
	code, pos int
	number    int64
	docTipo   int
	docNro    int64
	total     float64
	concepto  int
	cbteFch   string // yyyymmdd; vacío = no se compara
}

func (p *prepared) match(n int64) matchSpec {
	return matchSpec{code: p.code, pos: p.pos, number: n, docTipo: p.det.DocTipo, docNro: p.det.DocNro, total: float64(p.det.ImpTotal), concepto: p.det.Concepto, cbteFch: p.det.CbteFch}
}

// matches compara receptor, concepto, total y fecha: con varias instancias, dos ventas
// a consumidor final sin identificar por el mismo importe solo se distinguen por la fecha
// (y el número, que es la consulta).
func (m matchSpec) matches(c *wsfe.Comprobante) bool {
	return c.DocTipo == m.docTipo && c.DocNro == m.docNro && c.Concepto == m.concepto && math.Abs(float64(c.ImpTotal)-m.total) < 0.005 &&
		(m.cbteFch == "" || c.CbteFch == m.cbteFch)
}

type outcome int

const (
	unknown           outcome = iota // no se pudo consultar
	notFound                         // ARCA no lo tiene
	recovered                        // es el nuestro, autorizado
	recoveredRejected                // es el nuestro, rechazado
	numberTaken                      // ese número es de otro comprobante
)

// recover busca en ARCA el comprobante de un envío sin respuesta: hasta tres consultas
// con espera, cada una con su plazo. Con detach, sin depender del ctx del que llamó
// (que pudo ser lo que venció).
func (s *Service) recover(ctx context.Context, detach bool, m matchSpec) (*wsfe.Comprobante, outcome, error) {
	if detach {
		ctx = context.WithoutCancel(ctx)
	}
	return s.recoverWith(ctx, m, recoveryWaits)
}

// recoverWith consulta el número de m con esas esperas entre intentos.
func (s *Service) recoverWith(ctx context.Context, m matchSpec, waits []time.Duration) (*wsfe.Comprobante, outcome, error) {
	var last error
	for _, wait := range waits {
		if wait > 0 {
			if err := s.sleep(ctx, wait); err != nil {
				return nil, unknown, err
			}
		}
		cctx, cancel := context.WithTimeout(ctx, recoveryTimeout)
		got, err := s.fe.FECompConsultar(cctx, m.code, m.pos, m.number)
		cancel()
		var we *wsfe.Error
		switch {
		case err == nil:
			switch {
			case !m.matches(got):
				return got, numberTaken, nil
			case got.Resultado == "A" && got.CodAutorizacion != "":
				return got, recovered, nil
			}
			return got, recoveredRejected, nil
		case errors.Is(err, wsfe.ErrNoData) || (errors.As(err, &we) && we.NoData()):
			last = nil // ARCA no lo tiene (todavía): volver a mirar
		default:
			last = err
		}
	}
	if last != nil {
		return nil, unknown, last
	}
	return nil, notFound, nil
}

// Resolve averigua qué pasó con una emisión sin confirmar: Issued (con Recovered) si
// ARCA la autorizó, *RejectedError si la rechazó, ErrNotFound si no la tiene (todavía),
// *NumberTakenError (errors.Is ErrNumberTaken) con el comprobante encontrado si ese
// número tiene otros datos, u otro error si no se pudo consultar. Para volver a emitir
// sin riesgo de duplicar, usar Retry (mismo número).
func (s *Service) Resolve(ctx context.Context, u *UnconfirmedError) (*Issued, error) {
	if err := u.validate(); err != nil {
		return nil, err
	}
	code := typeCode(u.Ref.Class, u.Ref.Kind)
	m := matchSpec{code: code, pos: u.Ref.PointOfSale, number: u.Ref.Number, docTipo: u.Customer.DocType(), docNro: u.Customer.Number, total: u.Total, concepto: int(u.Concept) + 1, cbteFch: dateOf(u.Ref.Date)}
	if m.docTipo == 99 {
		m.docNro = 0
	}
	got, outcome, err := s.recover(ctx, false, m)
	switch outcome {
	case recovered:
		out := s.issued(got, u.Ref)
		out.Recovered = true
		return out, nil
	case recoveredRejected:
		return nil, &RejectedError{Ref: u.Ref, Observations: got.Observaciones}
	case numberTaken:
		return nil, &NumberTakenError{Ref: u.Ref, Found: s.issued(got, u.Ref)}
	case notFound:
		return nil, ErrNotFound
	}
	return nil, fmt.Errorf("invoices: no se pudo consultar %s: %w", u.Ref, err)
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
		if errors.Is(err, wsfe.ErrNoData) || (errors.As(err, &we) && we.NoData()) {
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
		Customer:   customers.TaxID{Type: idTypeOf(c.DocTipo), Number: c.DocNro},
		IssuerCUIT: s.cuit, CAEA: emissionKind(c.EmisionTipo) == EmissionCAEA,
	}
	for _, o := range c.Observaciones {
		out.Notes = append(out.Notes, Note{Code: o.Code, Text: o.Msg})
	}
	return out
}

// Cancel anula un comprobante emitiendo la nota de crédito espejo: mismos importes, IVA,
// tributos, concepto y receptor, asociada al original, con fecha de hoy (y vencimiento
// de pago hoy si era de servicios: ARCA exige que no sea anterior a la fecha de la nota).
// Solo facturas y notas de débito. Pasa por las mismas validaciones que Issue (punto de
// venta, receptor, fechas). Necesita la condición frente al IVA del receptor: la que
// guardó ARCA, la del padrón si el receptor tiene CUIT/CUIL, o consumidor final si estaba
// sin identificar; si no se puede saber, devuelve *ValidationError y hay que emitir la
// nota con Issue.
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
	iss, err := s.Issuer(ctx)
	if err != nil {
		return nil, err
	}
	original := s.issued(c, ref)
	now := s.now().In(arca.ART)
	today := day(now)
	concept := Products
	if c.Concepto >= 1 && c.Concepto <= 3 {
		concept = Concept(c.Concepto - 1)
	}
	mirror := Invoice{
		PointOfSale: original.Ref.PointOfSale, Kind: CreditNote, Concept: concept, Related: &original.Ref, Date: today,
		Customer: customers.Customer{TaxID: original.Customer, Tax: customers.TaxProfile{Category: customers.Category(cond)}},
	}
	det := c.DetRequest
	det.CondicionIVAReceptorId = cond
	det.CbteFch = wsfe.Date(today)
	if concept != Products {
		from, _ := wsfe.ParseDate(c.FchServDesde)
		to, _ := wsfe.ParseDate(c.FchServHasta)
		mirror.Service = &ServicePeriod{From: from, To: to, DueDate: today}
		det.FchVtoPago = wsfe.Date(today)
	}
	a := &amounts{total: int64(math.Round(float64(c.ImpTotal) * 100))}
	if _, problems := validate(&mirror, iss, ref.Class, a, today, now, s.threshold); len(problems) > 0 {
		return nil, &ValidationError{Problems: problems}
	}
	det.CbtesAsoc = wsfe.CbtesAsoc{{Tipo: original.Totals.Type, PtoVta: original.Ref.PointOfSale, Nro: original.Ref.Number, Cuit: s.cuit, CbteFch: c.CbteFch}}
	// La actividad de la factura (si la informó) se conserva: la nota es de la misma operación.
	det.Opcionales, det.Compradores, det.PeriodoAsoc = nil, nil, nil
	code := typeCode(ref.Class, CreditNote)
	totals := original.Totals
	totals.Type = code
	p := &prepared{class: ref.Class, kind: CreditNote, concept: concept, code: code, pos: original.Ref.PointOfSale, date: today, totals: totals, det: det}
	return s.send(ctx, p, original.Customer, 0)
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
			// Una B a quien por su condición no recibe B (responsable inscripto,
			// monotributista) solo pudo salir «como consumidor final»: la nota va igual.
			if class == ClassB && !cust.Tax.Category.AllowedClass(string(ClassB)) {
				return customers.FinalConsumer.Code(), nil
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
