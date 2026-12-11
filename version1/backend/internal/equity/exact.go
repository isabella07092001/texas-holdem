package equity

import (
	"context"
	"fmt"
	"math"
	"math/bits"
	"time"

	"texasholdem/internal/poker"
)

// ExactCalculator berechnet die Equity exakt, indem er alle möglichen
// Vervollständigungen (fehlende Boardkarten und Hände unbekannter Spieler) durchläuft.
type ExactCalculator struct {
	evaluator   poker.HandEvaluator
	maxOutcomes uint64
}

// NewExactCalculator erzeugt einen exakten Rechner. maxOutcomes begrenzt den Aufwand
// (0 = unbegrenzt).
func NewExactCalculator(ev poker.HandEvaluator, maxOutcomes uint64) *ExactCalculator {
	return &ExactCalculator{evaluator: ev, maxOutcomes: maxOutcomes}
}

// MaxOutcomes liefert die konfigurierte Obergrenze.
func (c *ExactCalculator) MaxOutcomes() uint64 { return c.maxOutcomes }

// Outcomes liefert die Anzahl der zu enumerierenden Möglichkeiten (gesättigt bei MaxUint64).
func (c *ExactCalculator) Outcomes(s *Scenario) uint64 {
	n := uint64(poker.DeckSize - s.used.Len())
	total := uint64(1)
	for range s.UnknownPlayers() {
		total = satMul(total, binomial(n, HoleCards))
		n -= HoleCards
	}
	return satMul(total, binomial(n, uint64(s.MissingBoardCards())))
}

// Feasible gibt an, ob die Situation innerhalb der Obergrenze exakt berechenbar ist.
func (c *ExactCalculator) Feasible(s *Scenario) bool {
	return c.maxOutcomes == 0 || c.Outcomes(s) <= c.maxOutcomes
}

// Calculate führt die vollständige Enumeration durch.
func (c *ExactCalculator) Calculate(ctx context.Context, s *Scenario) (*Result, error) {
	if !c.Feasible(s) {
		return nil, fmt.Errorf("%w (%d > %d)", ErrTooManyOutcomes, c.Outcomes(s), c.maxOutcomes)
	}
	start := time.Now()

	sd := newShowdown(c.evaluator, s)
	playerSlots, boardSlots := sd.slots(s)
	groups := append(playerSlots, boardSlots) // jede Gruppe wird als Kombination gezogen

	e := &enumeration{
		ctx:    ctx,
		deck:   s.RemainingDeck(),
		groups: groups,
		sd:     sd,
		tally:  newTally(s.NumPlayers()),
	}
	e.used = make([]bool, len(e.deck))
	e.next(0, 0, 0)
	if e.err != nil {
		return nil, e.err
	}
	return e.tally.result(s, MethodExact, time.Since(start)), nil
}

// enumeration durchläuft rekursiv alle Kartenzuteilungen. Innerhalb einer Gruppe
// (z. B. die zwei Hole Cards eines Spielers oder die fehlenden Boardkarten) ist die
// Reihenfolge egal, daher werden nur aufsteigende Indizes gewählt.
type enumeration struct {
	ctx    context.Context
	deck   []poker.Card
	used   []bool
	groups [][]*poker.Card
	sd     *showdown
	tally  *tally
	err    error
}

const ctxCheckInterval = 1 << 14

func (e *enumeration) next(group, pos, start int) bool {
	if group == len(e.groups) {
		e.sd.run(e.tally)
		if e.tally.samples%ctxCheckInterval == 0 {
			if err := e.ctx.Err(); err != nil {
				e.err = err
				return false
			}
		}
		return true
	}
	slots := e.groups[group]
	if pos == len(slots) {
		return e.next(group+1, 0, 0)
	}
	for i := start; i < len(e.deck); i++ {
		if e.used[i] {
			continue
		}
		e.used[i] = true
		*slots[pos] = e.deck[i]
		ok := e.next(group, pos+1, i+1)
		e.used[i] = false
		if !ok {
			return false
		}
	}
	return true
}

// binomial berechnet n über k.
func binomial(n, k uint64) uint64 {
	if k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	r := uint64(1)
	for i := uint64(0); i < k; i++ {
		r = r * (n - i) / (i + 1)
	}
	return r
}

// satMul multipliziert und begrenzt bei Überlauf auf MaxUint64.
func satMul(a, b uint64) uint64 {
	hi, lo := bits.Mul64(a, b)
	if hi != 0 {
		return math.MaxUint64
	}
	return lo
}
