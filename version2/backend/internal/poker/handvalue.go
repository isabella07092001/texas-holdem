package poker

import (
	"encoding/json"
	"fmt"
	"strings"
)

// HandValue beschreibt eine bewertete Hand so, dass zwei Hände vergleichbar sind –
// das Tupel von Peter Norvig (Folien 2–3): zuerst der HandVal, dann die für den
// Vergleich entscheidenden Ränge in absteigender Wichtigkeit.
//
// Beispiel Folie 3: vier Asse mit Dame als Kicker → <7, 14, 12>.
type HandValue struct {
	handVal HandVal
	ranks   [5]Rank // nicht benötigte Plätze sind 0
}

func newHandValue(v HandVal, ranks ...Rank) HandValue {
	hv := HandValue{handVal: v}
	copy(hv.ranks[:], ranks)
	return hv
}

// HandVal liefert die Kategorie der Hand.
func (v HandValue) HandVal() HandVal { return v.handVal }

// Ranks liefert die entscheidenden Ränge (ohne leere Plätze).
func (v HandValue) Ranks() []Rank {
	out := make([]Rank, 0, len(v.ranks))
	for _, r := range v.ranks {
		if r == 0 {
			break
		}
		out = append(out, r)
	}
	return out
}

// Tuple liefert das Norvig-Tupel als Zahlen, z. B. [7 14 12].
func (v HandValue) Tuple() []int {
	t := []int{int(v.handVal)}
	for _, r := range v.Ranks() {
		t = append(t, int(r))
	}
	return t
}

// Compare vergleicht zwei Werte wie Tupel: erst den HandVal, dann Rang für Rang.
// Ergebnis: -1 (v schwächer), 0 (gleich stark → Split), 1 (v stärker).
// Ein NotValid-Wert ist schwächer als jede gültige Hand.
func (v HandValue) Compare(o HandValue) int {
	if v.handVal != o.handVal {
		switch {
		case !v.handVal.Valid():
			return -1
		case !o.handVal.Valid():
			return 1
		case v.handVal < o.handVal:
			return -1
		default:
			return 1
		}
	}
	for i := range v.ranks {
		switch {
		case v.ranks[i] < o.ranks[i]:
			return -1
		case v.ranks[i] > o.ranks[i]:
			return 1
		}
	}
	return 0
}

// Beats gibt an, ob v stärker ist als o.
func (v HandValue) Beats(o HandValue) bool { return v.Compare(o) > 0 }

// String liefert z. B. "Poker <7, 14, 12>".
func (v HandValue) String() string {
	parts := make([]string, 0, 6)
	for _, n := range v.Tuple() {
		parts = append(parts, fmt.Sprint(n))
	}
	return fmt.Sprintf("%s <%s>", v.handVal, strings.Join(parts, ", "))
}

// MarshalJSON liefert {"handVal": "Poker", "tuple": [7, 14, 12]}.
func (v HandValue) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		HandVal HandVal `json:"handVal"`
		Tuple   []int   `json:"tuple"`
	}{v.handVal, v.Tuple()})
}
