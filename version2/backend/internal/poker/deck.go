package poker

import "math/rand/v2"

// DeckSize ist die Anzahl der Karten in einem vollständigen Deck.
const DeckSize = NumRanks * NumSuits

// Deck ist ein Kartenstapel.
type Deck struct {
	cards []Card
}

// NewDeck erzeugt ein vollständiges, sortiertes Deck mit 52 Karten.
func NewDeck() *Deck {
	return NewDeckWithout(0)
}

// NewDeckWithout erzeugt ein Deck ohne die Karten der Menge excluded.
func NewDeckWithout(excluded CardSet) *Deck {
	cards := make([]Card, 0, DeckSize-excluded.Len())
	for i := 0; i < DeckSize; i++ {
		c := cardFromIndex(i)
		if !excluded.Contains(c) {
			cards = append(cards, c)
		}
	}
	return &Deck{cards: cards}
}

// Len liefert die Anzahl der Karten im Deck.
func (d *Deck) Len() int { return len(d.cards) }

// Cards liefert eine Kopie der Karten im Deck.
func (d *Deck) Cards() []Card {
	out := make([]Card, len(d.cards))
	copy(out, d.cards)
	return out
}

// Remove entfernt die Karte c; liefert false, wenn sie nicht im Deck war.
func (d *Deck) Remove(c Card) bool {
	for i, x := range d.cards {
		if x == c {
			d.cards = append(d.cards[:i], d.cards[i+1:]...)
			return true
		}
	}
	return false
}

// Shuffle mischt das Deck mit dem gegebenen Zufallsgenerator.
func (d *Deck) Shuffle(rng *rand.Rand) {
	rng.Shuffle(len(d.cards), func(i, j int) { d.cards[i], d.cards[j] = d.cards[j], d.cards[i] })
}

// Draw nimmt n Karten von oben vom Deck. Sind weniger als n Karten vorhanden,
// werden alle restlichen geliefert.
func (d *Deck) Draw(n int) []Card {
	if n > len(d.cards) {
		n = len(d.cards)
	}
	drawn := make([]Card, n)
	copy(drawn, d.cards[:n])
	d.cards = d.cards[n:]
	return drawn
}
