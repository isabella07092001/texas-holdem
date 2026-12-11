package equity

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"texasholdem/internal/poker"
)

// Method bezeichnet ein Berechnungsverfahren.
type Method string

// Die verfügbaren Verfahren.
const (
	MethodAuto       Method = "auto"
	MethodExact      Method = "exact"
	MethodMonteCarlo Method = "montecarlo"
)

// ParseMethod liest ein Verfahren; ein leerer String bedeutet MethodAuto.
func ParseMethod(s string) (Method, error) {
	switch m := Method(strings.ToLower(strings.TrimSpace(s))); m {
	case "":
		return MethodAuto, nil
	case MethodAuto, MethodExact, MethodMonteCarlo:
		return m, nil
	}
	return "", fmt.Errorf("unknown method %q (use auto, exact or montecarlo)", s)
}

// ErrTooManyOutcomes wird geliefert, wenn eine exakte Berechnung zu aufwendig wäre.
var ErrTooManyOutcomes = errors.New("too many combinations for exact calculation, use montecarlo")

// Calculator berechnet die Equity aller Spieler einer Situation (Strategy-Pattern).
type Calculator interface {
	Calculate(ctx context.Context, s *Scenario) (*Result, error)
}

// Engine ist die Fabrik für Calculator-Objekte. Sie kennt die Standardeinstellungen
// und erzeugt pro Anfrage den passenden Rechner.
type Engine struct {
	evaluator         poker.HandEvaluator
	maxExactOutcomes  uint64
	defaultIterations int
	maxIterations     int
}

// EngineConfig enthält die Einstellungen einer Engine.
type EngineConfig struct {
	MaxExactOutcomes  uint64 // Obergrenze für exakte Enumeration (Auto-Modus und "exact")
	DefaultIterations int    // Monte-Carlo-Durchläufe, wenn keine angegeben sind
	MaxIterations     int    // Obergrenze für Monte-Carlo-Durchläufe pro Anfrage
}

// DefaultEngineConfig liefert sinnvolle Standardwerte.
func DefaultEngineConfig() EngineConfig {
	return EngineConfig{
		MaxExactOutcomes:  2_000_000,
		DefaultIterations: 200_000,
		MaxIterations:     5_000_000,
	}
}

// NewEngine erzeugt eine Engine.
func NewEngine(ev poker.HandEvaluator, cfg EngineConfig) *Engine {
	return &Engine{
		evaluator:         ev,
		maxExactOutcomes:  cfg.MaxExactOutcomes,
		defaultIterations: cfg.DefaultIterations,
		maxIterations:     cfg.MaxIterations,
	}
}

// Calculator liefert einen Rechner für das Verfahren m. iterations ≤ 0 bedeutet Standardwert.
func (e *Engine) Calculator(m Method, iterations int) (Calculator, error) {
	if iterations <= 0 {
		iterations = e.defaultIterations
	}
	if iterations > e.maxIterations {
		return nil, fmt.Errorf("iterations must not exceed %d", e.maxIterations)
	}
	exact := NewExactCalculator(e.evaluator, e.maxExactOutcomes)
	mc := NewMonteCarloCalculator(e.evaluator, iterations)
	switch m {
	case MethodExact:
		return exact, nil
	case MethodMonteCarlo:
		return mc, nil
	case MethodAuto, "":
		return NewAutoCalculator(exact, mc), nil
	}
	return nil, fmt.Errorf("unknown method %q", m)
}
