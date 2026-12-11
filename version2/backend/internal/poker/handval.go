package poker

import "encoding/json"

// HandVal ist der Aufzähltyp aus Folie 5 ("statt Zahlencodes").
// Die Reihenfolge entspricht der Stärke (Tabelle auf Folie 4, von unten nach oben),
// NotValid steht für "noch nicht bewertet" bzw. "keine gültige Hand".
type HandVal uint8

// Die Werte des Aufzähltyps – in Go-Schreibweise für
// HIGHCARD, ONEPAIR, TWOPAIRS, THREEOFAKIND, STRAIGHT, FLUSH, FULLHOUSE,
// POKER, STRAIGHTFLUSH, ROYALFLUSH, NOTVALID.
const (
	HighCard HandVal = iota
	OnePair
	TwoPairs
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	Poker // Vierling, Four of a Kind
	StraightFlush
	RoyalFlush
	NotValid
)

// NumHandVals ist die Anzahl der gültigen Werte (HighCard … RoyalFlush, ohne NotValid).
const NumHandVals = 10

var handValNames = [NumHandVals + 1]string{
	"High Card", "One Pair", "Two Pairs", "Three of a Kind", "Straight",
	"Flush", "Full House", "Poker", "Straight Flush", "Royal Flush", "Not Valid",
}

// Valid gibt an, ob es ein gültiger Wert (nicht NotValid) ist.
func (v HandVal) Valid() bool { return v < NotValid }

// String liefert den Namen, z. B. "Full House".
func (v HandVal) String() string {
	if v > NotValid {
		return handValNames[NotValid]
	}
	return handValNames[v]
}

// MarshalJSON serialisiert den Wert als Namen.
func (v HandVal) MarshalJSON() ([]byte, error) { return json.Marshal(v.String()) }

// AllHandVals liefert alle gültigen Werte aufsteigend (HighCard … RoyalFlush).
func AllHandVals() []HandVal {
	vals := make([]HandVal, NumHandVals)
	for i := range vals {
		vals[i] = HandVal(i)
	}
	return vals
}
