package poker

import "encoding/json"

// HandCategory ist die Kategorie einer Pokerhand (High Card bis Straight Flush).
type HandCategory uint8

// Die Handkategorien in aufsteigender Stärke.
const (
	HighCard HandCategory = iota
	OnePair
	TwoPair
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	FourOfAKind
	StraightFlush
)

// NumCategories ist die Anzahl der Handkategorien.
const NumCategories = 9

var categoryNames = [NumCategories]string{
	"High Card", "One Pair", "Two Pair", "Three of a Kind", "Straight",
	"Flush", "Full House", "Four of a Kind", "Straight Flush",
}

// AllCategories liefert alle Kategorien in aufsteigender Reihenfolge.
func AllCategories() []HandCategory {
	cats := make([]HandCategory, NumCategories)
	for i := range cats {
		cats[i] = HandCategory(i)
	}
	return cats
}

// String liefert den englischen Namen der Kategorie (stabiler Schlüssel für die API).
func (c HandCategory) String() string {
	if int(c) >= NumCategories {
		return "Unknown"
	}
	return categoryNames[c]
}

// MarshalJSON serialisiert die Kategorie als Name.
func (c HandCategory) MarshalJSON() ([]byte, error) { return json.Marshal(c.String()) }

// HandValue ist der Wert der besten 5-Karten-Hand. Größere Werte sind stärkere Hände,
// gleiche Werte bedeuten Split. Aufbau: Kategorie<<20 | fünf Ränge à 4 Bit (absteigende Wichtigkeit).
type HandValue uint32

const categoryShift = 20

func newHandValue(cat HandCategory, ranks ...Rank) HandValue {
	v := HandValue(cat) << categoryShift
	shift := uint(16)
	for _, r := range ranks {
		v |= HandValue(r) << shift
		shift -= 4
	}
	return v
}

// Category liefert die Kategorie der Hand.
func (v HandValue) Category() HandCategory { return HandCategory(v >> categoryShift) }

// Compare vergleicht zwei Handwerte: -1 (schwächer), 0 (gleich), 1 (stärker).
func (v HandValue) Compare(other HandValue) int {
	switch {
	case v < other:
		return -1
	case v > other:
		return 1
	}
	return 0
}

// String liefert den Kategorienamen.
func (v HandValue) String() string { return v.Category().String() }
