// Package equity berechnet Gewinnwahrscheinlichkeiten (Equity) für Texas-Hold'em-Situationen.
package equity

import (
	"fmt"

	"texasholdem/internal/poker"
)

// Grenzen einer Spielsituation.
const (
	MinPlayers = 2
	MaxPlayers = 10
	HoleCards  = 2
	BoardSize  = 5
)

// Player ist ein Spieler mit bekannten oder unbekannten Hole Cards.
type Player struct {
	hole []poker.Card // leer = unbekannte Hand
}

// Hole liefert eine Kopie der Hole Cards (leer, wenn unbekannt).
func (p Player) Hole() []poker.Card { return append([]poker.Card(nil), p.hole...) }

// Known gibt an, ob die Hole Cards des Spielers bekannt sind.
func (p Player) Known() bool { return len(p.hole) == HoleCards }

// Scenario ist eine validierte, unveränderliche Spielsituation.
type Scenario struct {
	players []Player
	board   []poker.Card
	dead    []poker.Card
	used    poker.CardSet
}

// NewScenario erzeugt eine Spielsituation und prüft sie auf Gültigkeit:
// 2–10 Spieler mit je 0 (unbekannt) oder 2 Karten, 0–5 Boardkarten,
// keine doppelten Karten und genügend Restkarten für alle fehlenden Karten.
func NewScenario(hands [][]poker.Card, board, dead []poker.Card) (*Scenario, error) {
	if len(hands) < MinPlayers || len(hands) > MaxPlayers {
		return nil, fmt.Errorf("need %d to %d players, got %d", MinPlayers, MaxPlayers, len(hands))
	}
	if len(board) > BoardSize {
		return nil, fmt.Errorf("board can have at most %d cards, got %d", BoardSize, len(board))
	}

	s := &Scenario{
		players: make([]Player, len(hands)),
		board:   append([]poker.Card(nil), board...),
		dead:    append([]poker.Card(nil), dead...),
	}

	add := func(c poker.Card) error {
		if !c.IsValid() {
			return fmt.Errorf("invalid card")
		}
		if s.used.Contains(c) {
			return fmt.Errorf("duplicate card: %s", c)
		}
		s.used = s.used.With(c)
		return nil
	}

	for i, h := range hands {
		if len(h) != 0 && len(h) != HoleCards {
			return nil, fmt.Errorf("player %d must have 0 (unknown) or %d cards, got %d", i+1, HoleCards, len(h))
		}
		for _, c := range h {
			if err := add(c); err != nil {
				return nil, err
			}
		}
		s.players[i] = Player{hole: append([]poker.Card(nil), h...)}
	}
	for _, c := range s.board {
		if err := add(c); err != nil {
			return nil, err
		}
	}
	for _, c := range s.dead {
		if err := add(c); err != nil {
			return nil, err
		}
	}

	needed := s.MissingBoardCards() + HoleCards*len(s.UnknownPlayers())
	if remaining := poker.DeckSize - s.used.Len(); needed > remaining {
		return nil, fmt.Errorf("not enough cards left: need %d, only %d remaining", needed, remaining)
	}
	return s, nil
}

// NumPlayers liefert die Anzahl der Spieler.
func (s *Scenario) NumPlayers() int { return len(s.players) }

// Player liefert den Spieler mit Index i.
func (s *Scenario) Player(i int) Player { return s.players[i] }

// Board liefert eine Kopie der bekannten Boardkarten.
func (s *Scenario) Board() []poker.Card { return append([]poker.Card(nil), s.board...) }

// Dead liefert eine Kopie der toten Karten.
func (s *Scenario) Dead() []poker.Card { return append([]poker.Card(nil), s.dead...) }

// MissingBoardCards liefert die Anzahl noch auszuteilender Boardkarten.
func (s *Scenario) MissingBoardCards() int { return BoardSize - len(s.board) }

// UnknownPlayers liefert die Indizes der Spieler mit unbekannter Hand.
func (s *Scenario) UnknownPlayers() []int {
	var idx []int
	for i, p := range s.players {
		if !p.Known() {
			idx = append(idx, i)
		}
	}
	return idx
}

// RemainingDeck liefert alle Karten, die noch nicht vergeben sind.
func (s *Scenario) RemainingDeck() []poker.Card {
	return poker.NewDeckWithout(s.used).Cards()
}
