package equity

import (
	"context"
	"math/rand/v2"
	"runtime"
	"sync"
	"time"

	"texasholdem/internal/poker"
)

// MonteCarloCalculator schätzt die Equity durch zufällige Simulation.
// Die Durchläufe werden auf mehrere Goroutinen verteilt.
type MonteCarloCalculator struct {
	evaluator  poker.HandEvaluator
	iterations int
	workers    int
	seed       uint64 // 0 = zufällig
}

// NewMonteCarloCalculator erzeugt einen Simulationsrechner mit so vielen
// Goroutinen wie CPU-Kerne vorhanden sind.
func NewMonteCarloCalculator(ev poker.HandEvaluator, iterations int) *MonteCarloCalculator {
	return &MonteCarloCalculator{evaluator: ev, iterations: max(1, iterations), workers: runtime.NumCPU()}
}

// WithSeed liefert eine Kopie mit festem Startwert (reproduzierbare Ergebnisse, z. B. in Tests).
func (c *MonteCarloCalculator) WithSeed(seed uint64) *MonteCarloCalculator {
	cp := *c
	cp.seed = seed
	return &cp
}

// WithWorkers liefert eine Kopie mit der angegebenen Anzahl Goroutinen.
func (c *MonteCarloCalculator) WithWorkers(n int) *MonteCarloCalculator {
	cp := *c
	cp.workers = max(1, n)
	return &cp
}

// Iterations liefert die Anzahl der Simulationen.
func (c *MonteCarloCalculator) Iterations() int { return c.iterations }

// Calculate führt die Simulation durch.
func (c *MonteCarloCalculator) Calculate(ctx context.Context, s *Scenario) (*Result, error) {
	start := time.Now()
	seed := c.seed
	if seed == 0 {
		seed = rand.Uint64()
	}
	workers := min(c.workers, c.iterations)

	tallies := make([]*tally, workers)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		n := c.iterations / workers
		if w < c.iterations%workers {
			n++
		}
		wg.Add(1)
		go func(w, n int) {
			defer wg.Done()
			rng := rand.New(rand.NewPCG(seed, uint64(w)))
			tallies[w], errs[w] = c.simulate(ctx, s, rng, n)
		}(w, n)
	}
	wg.Wait()

	total := newTally(s.NumPlayers())
	for w := range tallies {
		if errs[w] != nil {
			return nil, errs[w]
		}
		total.merge(tallies[w])
	}
	return total.result(s, MethodMonteCarlo, time.Since(start)), nil
}

// simulate führt n Durchläufe aus. Für jeden Durchlauf werden die benötigten
// Karten per partiellem Fisher-Yates-Shuffle aus dem Restdeck gezogen.
func (c *MonteCarloCalculator) simulate(ctx context.Context, s *Scenario, rng *rand.Rand, n int) (*tally, error) {
	sd := newShowdown(c.evaluator, s)
	playerSlots, boardSlots := sd.slots(s)
	var slots []*poker.Card
	for _, ps := range playerSlots {
		slots = append(slots, ps...)
	}
	slots = append(slots, boardSlots...)

	deck := s.RemainingDeck()
	t := newTally(s.NumPlayers())
	for i := 0; i < n; i++ {
		if i%ctxCheckInterval == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		for j, slot := range slots {
			k := j + rng.IntN(len(deck)-j)
			deck[j], deck[k] = deck[k], deck[j]
			*slot = deck[j]
		}
		sd.run(t)
	}
	return t, nil
}
