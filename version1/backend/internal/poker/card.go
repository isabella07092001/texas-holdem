// Package poker enthält das Domänenmodell für Texas Hold'em:
// Karten, Kartenmengen, Deck und die Bewertung von Händen.
package poker

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Suit ist die Farbe einer Karte.
type Suit uint8

// Die vier Farben.
const (
	Clubs Suit = iota
	Diamonds
	Hearts
	Spades
)

// NumSuits ist die Anzahl der Farben.
const NumSuits = 4

const suitChars = "cdhs"

// String liefert das Kürzel der Farbe (c, d, h, s).
func (s Suit) String() string {
	if s >= NumSuits {
		return "?"
	}
	return string(suitChars[s])
}

// Symbol liefert das Unicode-Symbol der Farbe.
func (s Suit) Symbol() string {
	switch s {
	case Clubs:
		return "♣"
	case Diamonds:
		return "♦"
	case Hearts:
		return "♥"
	case Spades:
		return "♠"
	}
	return "?"
}

// Rank ist der Rang einer Karte (2 bis Ass = 14).
type Rank uint8

// Die dreizehn Ränge.
const (
	Two Rank = iota + 2
	Three
	Four
	Five
	Six
	Seven
	Eight
	Nine
	Ten
	Jack
	Queen
	King
	Ace
)

// NumRanks ist die Anzahl der Ränge.
const NumRanks = 13

const rankChars = "23456789TJQKA"

// Valid gibt an, ob der Rang im gültigen Bereich liegt.
func (r Rank) Valid() bool { return r >= Two && r <= Ace }

// String liefert das Kürzel des Rangs (2–9, T, J, Q, K, A).
func (r Rank) String() string {
	if !r.Valid() {
		return "?"
	}
	return string(rankChars[r-Two])
}

// Card ist eine Spielkarte. Der Nullwert ist keine gültige Karte;
// Karten werden über NewCard oder ParseCard erzeugt.
type Card struct {
	rank Rank
	suit Suit
}

// NewCard erzeugt eine Karte und prüft Rang und Farbe.
func NewCard(rank Rank, suit Suit) (Card, error) {
	if !rank.Valid() {
		return Card{}, fmt.Errorf("invalid rank: %d", rank)
	}
	if suit >= NumSuits {
		return Card{}, fmt.Errorf("invalid suit: %d", suit)
	}
	return Card{rank: rank, suit: suit}, nil
}

// cardFromIndex erzeugt die Karte zu einem Index 0..51.
func cardFromIndex(i int) Card {
	return Card{rank: Rank(i/NumSuits) + Two, suit: Suit(i % NumSuits)}
}

// ParseCard liest eine Karte wie "As", "Td", "10h" oder "kc" (Groß-/Kleinschreibung egal).
func ParseCard(s string) (Card, error) {
	str := strings.TrimSpace(s)
	if strings.HasPrefix(str, "10") {
		str = "T" + str[2:]
	}
	if len(str) != 2 {
		return Card{}, fmt.Errorf("invalid card %q: expected rank and suit, e.g. \"As\"", s)
	}
	ri := strings.IndexByte(rankChars, upper(str[0]))
	if ri < 0 {
		return Card{}, fmt.Errorf("invalid card %q: unknown rank %q", s, str[0])
	}
	si := strings.IndexByte(suitChars, lower(str[1]))
	if si < 0 {
		return Card{}, fmt.Errorf("invalid card %q: unknown suit %q", s, str[1])
	}
	return Card{rank: Rank(ri) + Two, suit: Suit(si)}, nil
}

// MustParseCard ist wie ParseCard, löst bei Fehlern aber eine Panic aus (für Tests/Konstanten).
func MustParseCard(s string) Card {
	c, err := ParseCard(s)
	if err != nil {
		panic(err)
	}
	return c
}

// ParseCards liest mehrere Karten.
func ParseCards(ss []string) ([]Card, error) {
	cards := make([]Card, 0, len(ss))
	for _, s := range ss {
		c, err := ParseCard(s)
		if err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, nil
}

// MustParseCards liest eine durch Leerzeichen getrennte Liste wie "As Kd 7c".
func MustParseCards(s string) []Card {
	cards, err := ParseCards(strings.Fields(s))
	if err != nil {
		panic(err)
	}
	return cards
}

// Rank liefert den Rang der Karte.
func (c Card) Rank() Rank { return c.rank }

// Suit liefert die Farbe der Karte.
func (c Card) Suit() Suit { return c.suit }

// IsValid gibt an, ob es sich um eine gültige Karte handelt (nicht der Nullwert).
func (c Card) IsValid() bool { return c.rank.Valid() && c.suit < NumSuits }

// Index liefert eine eindeutige Nummer 0..51.
func (c Card) Index() int { return int(c.rank-Two)*NumSuits + int(c.suit) }

// String liefert die Kurzschreibweise, z. B. "As".
func (c Card) String() string { return c.rank.String() + c.suit.String() }

// MarshalJSON serialisiert die Karte als String, z. B. "As".
func (c Card) MarshalJSON() ([]byte, error) { return json.Marshal(c.String()) }

// UnmarshalJSON liest eine Karte aus einem JSON-String.
func (c *Card) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	parsed, err := ParseCard(s)
	if err != nil {
		return err
	}
	*c = parsed
	return nil
}

func upper(b byte) byte {
	if b >= 'a' && b <= 'z' {
		return b - 'a' + 'A'
	}
	return b
}

func lower(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b - 'A' + 'a'
	}
	return b
}
