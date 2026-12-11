package poker

import "math/bits"

// CardSet ist eine Menge von Karten, gespeichert als 52-Bit-Maske.
// Sie eignet sich zum schnellen Prüfen auf doppelte Karten.
type CardSet uint64

// NewCardSet erzeugt eine Menge aus den übergebenen Karten.
func NewCardSet(cards ...Card) CardSet {
	var s CardSet
	for _, c := range cards {
		s = s.With(c)
	}
	return s
}

// With liefert eine neue Menge, die zusätzlich c enthält.
func (s CardSet) With(c Card) CardSet { return s | 1<<uint(c.Index()) }

// Without liefert eine neue Menge ohne c.
func (s CardSet) Without(c Card) CardSet { return s &^ (1 << uint(c.Index())) }

// Contains prüft, ob c in der Menge enthalten ist.
func (s CardSet) Contains(c Card) bool { return s&(1<<uint(c.Index())) != 0 }

// Len liefert die Anzahl der Karten.
func (s CardSet) Len() int { return bits.OnesCount64(uint64(s)) }

// Cards liefert die enthaltenen Karten aufsteigend nach Index.
func (s CardSet) Cards() []Card {
	cards := make([]Card, 0, s.Len())
	for m := uint64(s); m != 0; m &= m - 1 {
		cards = append(cards, cardFromIndex(bits.TrailingZeros64(m)))
	}
	return cards
}
