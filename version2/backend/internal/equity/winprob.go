package equity

import (
	"context"
	"fmt"

	"texasholdem/internal/poker"
)

// WinProbCalculator ist die einfache Schnittstelle für das Frontend:
//
//	calcWinProb(playerCards, talon, nrOfPlayers) → Wert zwischen 0 und 1
//
// Bekannt sind nur die eigenen zwei Karten und der Talon (die offenen
// Gemeinschaftskarten). Die Karten der übrigen nrOfPlayers−1 Spieler sind
// unbekannt; es wird über alle möglichen Verteilungen gemittelt.
//
// Intern wird ein Scenario gebaut und an den Auto-Rechner der Engine übergeben:
// exakt, wenn die Zahl der Möglichkeiten klein genug ist, sonst Monte Carlo.
type WinProbCalculator struct {
	engine *Engine
}

// NewWinProbCalculator erzeugt den Rechner auf Basis einer Engine.
func NewWinProbCalculator(engine *Engine) *WinProbCalculator {
	return &WinProbCalculator{engine: engine}
}

// WinProb ist das ausführliche Ergebnis von CalcWinProbDetailed.
type WinProb struct {
	Probability float64 // Gewinnwahrscheinlichkeit = Equity (Split-Pots anteilig)
	Win         float64 // Wahrscheinlichkeit, den Pot allein zu gewinnen
	Tie         float64 // Wahrscheinlichkeit für einen Split-Pot
	Method      Method  // tatsächlich verwendetes Verfahren (exact / montecarlo)
	Samples     uint64  // Anzahl ausgewerteter Boards bzw. Simulationen
}

// CalcWinProb liefert die Gewinnwahrscheinlichkeit (0 … 1) des Spielers mit
// den Karten playerCards bei offenem Talon talon und nrOfPlayers Spielern am
// Tisch (einschließlich des Spielers selbst).
//
// Ein Split-Pot zählt anteilig: Teilt man den Pot mit einem Gegner, zählt das
// als ½ Gewinn. Der Wert ist damit der erwartete Anteil am Pot (Equity), und
// bei n Spielern mit gleich guten Karten ergibt sich genau 1/n.
//
// Gültig sind: genau 2 playerCards, ein Talon mit 0 (Pre-Flop), 3 (Flop),
// 4 (Turn) oder 5 (River) Karten, 2 bis 10 Spieler und keine doppelten Karten.
func (w *WinProbCalculator) CalcWinProb(ctx context.Context, playerCards, talon []poker.Card, nrOfPlayers int) (float64, error) {
	r, err := w.CalcWinProbDetailed(ctx, playerCards, talon, nrOfPlayers)
	if err != nil {
		return 0, err
	}
	return r.Probability, nil
}

// CalcWinProbDetailed rechnet wie CalcWinProb, liefert aber zusätzlich
// Sieg-/Split-Anteile und das verwendete Verfahren.
func (w *WinProbCalculator) CalcWinProbDetailed(ctx context.Context, playerCards, talon []poker.Card, nrOfPlayers int) (WinProb, error) {
	s, err := newWinProbScenario(playerCards, talon, nrOfPlayers)
	if err != nil {
		return WinProb{}, err
	}
	calc, err := w.engine.Calculator(MethodAuto, 0)
	if err != nil {
		return WinProb{}, err
	}
	res, err := calc.Calculate(ctx, s)
	if err != nil {
		return WinProb{}, err
	}
	me := res.Players[0]
	return WinProb{
		Probability: clamp01(me.Equity),
		Win:         me.Win,
		Tie:         me.Tie,
		Method:      res.Method,
		Samples:     res.Samples,
	}, nil
}

// newWinProbScenario prüft die Eingaben und baut daraus ein Scenario:
// Spieler 0 = der eigene Spieler, Spieler 1 … n−1 = unbekannte Gegner.
func newWinProbScenario(playerCards, talon []poker.Card, nrOfPlayers int) (*Scenario, error) {
	if len(playerCards) != HoleCards {
		return nil, fmt.Errorf("playerCards must contain exactly %d cards, got %d", HoleCards, len(playerCards))
	}
	switch len(talon) {
	case 0, 3, 4, 5: // Pre-Flop, Flop, Turn, River
	default:
		return nil, fmt.Errorf("talon must have 0, 3, 4 or 5 cards, got %d", len(talon))
	}
	if nrOfPlayers < MinPlayers || nrOfPlayers > MaxPlayers {
		return nil, fmt.Errorf("nrOfPlayers must be between %d and %d, got %d", MinPlayers, MaxPlayers, nrOfPlayers)
	}
	hands := make([][]poker.Card, nrOfPlayers) // Gegner bleiben nil = unbekannt
	hands[0] = playerCards
	return NewScenario(hands, talon, nil)
}

func clamp01(x float64) float64 {
	switch {
	case x < 0:
		return 0
	case x > 1:
		return 1
	}
	return x
}
