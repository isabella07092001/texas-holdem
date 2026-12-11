// Package poker enthält das Domänenmodell nach den Folien
// "Bewertung einer Hand nach Texas Hold'em Regeln": Card, Hand, HandVal
// und das zweidimensionale Array CardsCalculator zur Bewertung einer Hand.
package poker

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Suit ist die Farbe einer Karte. Die Reihenfolge entspricht den Zeilen
// des 2D-Arrays auf den Folien: C (0), D (1), H (2), S (3).
type Suit uint8

// Die vier Farben.
const (
	Club    Suit = iota // Kreuz
	Diamond             // Karo
	Heart               // Herz
	Spade               // Pik
)

// NumSuits ist die Anzahl der Farben (= Zeilen 0..3 im 2D-Array).
const NumSuits = 4

const suitChars = "cdhs"

var suitSymbols = [NumSuits]string{"♣", "♦", "♥", "♠"}
var suitNames = [NumSuits]string{"CLUB", "DIAMOND", "HEART", "SPADE"}

// String liefert das Kürzel der Farbe (c, d, h, s).
func (s Suit) String() string {
	if s >= NumSuits {
		return "?"
	}
	return string(suitChars[s])
}

// Symbol liefert das Unicode-Symbol der Farbe.
func (s Suit) Symbol() string {
	if s >= NumSuits {
		return "?"
	}
	return suitSymbols[s]
}

// Name liefert den Namen wie auf den Folien (CLUB, DIAMOND, HEART, SPADE).
func (s Suit) Name() string {
	if s >= NumSuits {
		return "?"
	}
	return suitNames[s]
}

// Rank ist der Rang einer Karte. Codierung nach Peter Norvig (Folie 2):
// 2–10 für die Zahlenwerte, Jack 11, Queen 12, King 13, Ace 14.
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

// NumRanks ist die Anzahl der Ränge (= Spalten 0..12 im 2D-Array).
const NumRanks = 13

const rankChars = "23456789TJQKA"

var rankNames = [NumRanks]string{
	"TWO", "THREE", "FOUR", "FIVE", "SIX", "SEVEN", "EIGHT", "NINE", "TEN", "JACK", "QUEEN", "KING", "ACE",
}

// Valid gibt an, ob der Rang im Bereich 2..14 liegt.
func (r Rank) Valid() bool { return r >= Two && r <= Ace }

// String liefert das Kürzel des Rangs (2–9, T, J, Q, K, A).
func (r Rank) String() string {
	if !r.Valid() {
		return "?"
	}
	return string(rankChars[r-Two])
}

// Name liefert den Namen wie auf den Folien (TWO … ACE).
func (r Rank) Name() string {
	if !r.Valid() {
		return "?"
	}
	return rankNames[r-Two]
}

// column liefert die Spalte des Rangs im 2D-Array (Two → 0, Ace → 12).
func (r Rank) column() int { return int(r - Two) }

// rankOfColumn ist die Umkehrung von column.
func rankOfColumn(col int) Rank { return Rank(col) + Two }

// Card ist eine Spielkarte mit Farbe und Rang (Folie 7). Der Nullwert ist
// keine gültige Karte; Karten entstehen über NewCard oder ParseCard.
type Card struct {
	suit Suit
	rank Rank
}

// NewCard erzeugt eine Karte – wie der Konstruktor Card(Suit s, Rank r) auf den Folien.
func NewCard(s Suit, r Rank) (Card, error) {
	if s >= NumSuits {
		return Card{}, fmt.Errorf("invalid suit: %d", s)
	}
	if !r.Valid() {
		return Card{}, fmt.Errorf("invalid rank: %d", r)
	}
	return Card{suit: s, rank: r}, nil
}

// cardFromIndex erzeugt die Karte zu einem Index 0..51.
func cardFromIndex(i int) Card {
	return Card{rank: rankOfColumn(i / NumSuits), suit: Suit(i % NumSuits)}
}

// ParseCard liest eine Karte wie "As", "Td", "10h" oder "kc".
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
	return Card{suit: Suit(si), rank: rankOfColumn(ri)}, nil
}

// MustParseCard ist wie ParseCard, löst bei Fehlern aber eine Panic aus (für Tests).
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

// Suit liefert die Farbe.
func (c Card) Suit() Suit { return c.suit }

// Rank liefert den Rang.
func (c Card) Rank() Rank { return c.rank }

// IsValid gibt an, ob es sich um eine gültige Karte handelt (nicht der Nullwert).
func (c Card) IsValid() bool { return c.rank.Valid() && c.suit < NumSuits }

// Index liefert eine eindeutige Nummer 0..51 (Rang aufsteigend, je Rang C, D, H, S).
func (c Card) Index() int { return c.rank.column()*NumSuits + int(c.suit) }

// String liefert die Kurzschreibweise, z. B. "As".
func (c Card) String() string { return c.rank.String() + c.suit.String() }

// Display liefert die Anzeigeform mit Symbol, z. B. "A♠" (display() auf Folie 7).
func (c Card) Display() string {
	r := c.rank.String()
	if c.rank == Ten {
		r = "10"
	}
	return r + c.suit.Symbol()
}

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
