// Package api stellt die Equity-Berechnung als JSON-REST-API bereit.
package api

import (
	"texasholdem/internal/equity"
	"texasholdem/internal/poker"
)

// PlayerDTO beschreibt einen Spieler in einer Anfrage. Leere Karten = unbekannte Hand.
type PlayerDTO struct {
	Cards []string `json:"cards"`
}

// EquityRequest ist der Body von POST /api/v1/equity.
type EquityRequest struct {
	Players    []PlayerDTO `json:"players"`
	Board      []string    `json:"board"`
	Dead       []string    `json:"dead"`
	Method     string      `json:"method,omitempty"`
	Iterations int         `json:"iterations,omitempty"`
}

// PlayerResultDTO ist das Ergebnis eines Spielers.
type PlayerResultDTO struct {
	Cards            []poker.Card       `json:"cards"`
	Win              float64            `json:"win"`
	Tie              float64            `json:"tie"`
	Lose             float64            `json:"lose"`
	Equity           float64            `json:"equity"`
	HandDistribution map[string]float64 `json:"handDistribution"`
}

// EquityResponse ist die Antwort von POST /api/v1/equity.
type EquityResponse struct {
	Method     equity.Method     `json:"method"`
	Samples    uint64            `json:"samples"`
	DurationMs int64             `json:"durationMs"`
	Players    []PlayerResultDTO `json:"players"`
}

// EvaluateRequest ist der Body von POST /api/v1/evaluate.
type EvaluateRequest struct {
	Cards []string `json:"cards"`
}

// EvaluateResponse ist die Antwort von POST /api/v1/evaluate.
type EvaluateResponse struct {
	HandVal         poker.HandVal `json:"handVal"`         // z. B. "Full House"
	Tuple           []int         `json:"tuple"`           // Norvig-Tupel, z. B. [6, 13, 10]
	BestFive        []poker.Card  `json:"bestFive"`        // die fünf Karten der besten Hand
	CardsCalculator [][]int       `json:"cardsCalculator"` // das 2D-Array der Folien (5 × 14)
}

// newEvaluateResponse baut die Antwort aus einer bewerteten Hand.
func newEvaluateResponse(h *poker.Hand) EvaluateResponse {
	calc := h.CardsCalculator()
	return EvaluateResponse{
		HandVal:         h.HandVal(),
		Tuple:           h.Value().Tuple(),
		BestFive:        h.BestFive(),
		CardsCalculator: calc.Rows(),
	}
}

// ErrorResponse ist der Body bei Fehlern.
type ErrorResponse struct {
	Error string `json:"error"`
}

// newEquityResponse wandelt ein Ergebnis des Domänenmodells in das API-Format.
func newEquityResponse(r *equity.Result) EquityResponse {
	resp := EquityResponse{
		Method:     r.Method,
		Samples:    r.Samples,
		DurationMs: r.Duration.Milliseconds(),
		Players:    make([]PlayerResultDTO, len(r.Players)),
	}
	for i, p := range r.Players {
		dist := make(map[string]float64, poker.NumHandVals)
		for _, v := range poker.AllHandVals() {
			dist[v.String()] = p.HandDistribution[v]
		}
		cards := p.Hole
		if cards == nil {
			cards = []poker.Card{}
		}
		resp.Players[i] = PlayerResultDTO{
			Cards:            cards,
			Win:              p.Win,
			Tie:              p.Tie,
			Lose:             p.Lose,
			Equity:           p.Equity,
			HandDistribution: dist,
		}
	}
	return resp
}

// toScenario wandelt die Anfrage in eine validierte Spielsituation.
func (req EquityRequest) toScenario() (*equity.Scenario, error) {
	hands := make([][]poker.Card, len(req.Players))
	for i, p := range req.Players {
		cards, err := poker.ParseCards(p.Cards)
		if err != nil {
			return nil, err
		}
		hands[i] = cards
	}
	board, err := poker.ParseCards(req.Board)
	if err != nil {
		return nil, err
	}
	dead, err := poker.ParseCards(req.Dead)
	if err != nil {
		return nil, err
	}
	return equity.NewScenario(hands, board, dead)
}
