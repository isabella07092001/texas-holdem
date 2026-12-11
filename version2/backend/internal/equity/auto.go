package equity

import "context"

// AutoCalculator wählt je Situation das passende Verfahren: exakt, wenn die
// Anzahl der Möglichkeiten unter der Obergrenze liegt, sonst Monte Carlo.
type AutoCalculator struct {
	exact      *ExactCalculator
	monteCarlo *MonteCarloCalculator
}

// NewAutoCalculator erzeugt einen AutoCalculator aus den beiden Strategien.
func NewAutoCalculator(exact *ExactCalculator, mc *MonteCarloCalculator) *AutoCalculator {
	return &AutoCalculator{exact: exact, monteCarlo: mc}
}

// Choose liefert den Rechner, der für s verwendet wird.
func (a *AutoCalculator) Choose(s *Scenario) Calculator {
	if a.exact.Feasible(s) {
		return a.exact
	}
	return a.monteCarlo
}

// Calculate delegiert an den gewählten Rechner.
func (a *AutoCalculator) Calculate(ctx context.Context, s *Scenario) (*Result, error) {
	return a.Choose(s).Calculate(ctx, s)
}
