package tests

import (
	"encoding/json"
	"testing"

	"texasholdem/internal/poker"
)

// ---------- HandCategory ----------

func TestHandCategoryOrderAndNames(t *testing.T) {
	want := []struct {
		cat  poker.HandCategory
		num  int
		name string
	}{
		{poker.HighCard, 0, "High Card"},
		{poker.OnePair, 1, "One Pair"},
		{poker.TwoPair, 2, "Two Pair"},
		{poker.ThreeOfAKind, 3, "Three of a Kind"},
		{poker.Straight, 4, "Straight"},
		{poker.Flush, 5, "Flush"},
		{poker.FullHouse, 6, "Full House"},
		{poker.FourOfAKind, 7, "Four of a Kind"},
		{poker.StraightFlush, 8, "Straight Flush"},
	}
	if len(want) != poker.NumCategories {
		t.Fatalf("NumCategories = %d", poker.NumCategories)
	}
	for _, tt := range want {
		if int(tt.cat) != tt.num {
			t.Errorf("%s has number %d, want %d", tt.name, tt.cat, tt.num)
		}
		if tt.cat.String() != tt.name {
			t.Errorf("category %d: String() = %q, want %q", tt.num, tt.cat, tt.name)
		}
	}
}

func TestHandCategoryUnknown(t *testing.T) {
	for _, c := range []poker.HandCategory{9, 15, 255} {
		if c.String() != "Unknown" {
			t.Errorf("HandCategory(%d).String() = %q", c, c.String())
		}
	}
}

func TestAllCategories(t *testing.T) {
	all := poker.AllCategories()
	if len(all) != poker.NumCategories {
		t.Fatalf("len = %d", len(all))
	}
	for i, c := range all {
		if int(c) != i {
			t.Errorf("position %d holds %s", i, c)
		}
	}
	// Jeder Aufruf liefert eine neue Liste – Änderungen dürfen nicht durchschlagen.
	all[0] = poker.StraightFlush
	if poker.AllCategories()[0] != poker.HighCard {
		t.Error("AllCategories must return a fresh slice")
	}
}

func TestHandCategoryMarshalJSON(t *testing.T) {
	data, err := json.Marshal(map[string]poker.HandCategory{"c": poker.FullHouse})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"c":"Full House"}` {
		t.Errorf("json = %s", data)
	}
}

// ---------- HandValue ----------

// TestHandValueEncoding prüft den Aufbau der Zahl:
// Kategorie<<20 | Rang1<<16 | Rang2<<12 | Rang3<<8 | Rang4<<4 | Rang5.
// In Hex-Schreibweise steht jede Ziffer für einen 4-Bit-Bereich.
func TestHandValueEncoding(t *testing.T) {
	ev := poker.NewEvaluator()
	tests := []struct {
		hand string
		want poker.HandValue
		desc string
	}{
		{"Kc Kd Kh Ac Ad", 0x6DE000, "Full House (6), K (D) über A (E)"},
		{"As Ks Qs Js Ts", 0x8E0000, "Straight Flush (8) bis Ass (E)"},
		{"Ac 2d 3h 4s 5c", 0x450000, "Straße (4) bis Fünf (5) – Wheel"},
		{"Ac Jd 9h 7s 4c", 0x0EB974, "High Card (0): A J 9 7 4"},
		{"Ac Ad Kh 9s 4c", 0x1ED940, "Paar (1) Asse, Kicker K 9 4"},
		{"9c 9d 9h 9s Ac", 0x79E000, "Vierling (7) Neunen, Kicker A"},
		{"Ac Ad Kh Ks Qc", 0x2EDC00, "Zwei Paare (2) A und K, Kicker Q"},
	}
	for _, tt := range tests {
		if got := ev.Evaluate(cards(tt.hand)); got != tt.want {
			t.Errorf("%s (%s): got %s, want %s", tt.hand, tt.desc, hex(got), hex(tt.want))
		}
	}
}

func TestHandValueCategory(t *testing.T) {
	ev := poker.NewEvaluator()
	v := ev.Evaluate(cards("Kc Kd Kh Ac Ad"))
	if v.Category() != poker.FullHouse {
		t.Errorf("Category() = %s", v.Category())
	}
	if v.String() != "Full House" {
		t.Errorf("String() = %q", v.String())
	}
	if poker.HandValue(0).Category() != poker.HighCard {
		t.Error("zero value should be High Card")
	}
}

func TestHandValueCompare(t *testing.T) {
	ev := poker.NewEvaluator()
	strong := ev.Evaluate(cards("Ac Ad Ah Kc Kd"))
	weak := ev.Evaluate(cards("2c 3d 4h 5s 7c"))

	if strong.Compare(weak) != 1 {
		t.Error("stronger.Compare(weaker) should be 1")
	}
	if weak.Compare(strong) != -1 {
		t.Error("weaker.Compare(stronger) should be -1")
	}
	if strong.Compare(strong) != 0 {
		t.Error("Compare with itself should be 0")
	}
	// Compare und < müssen übereinstimmen.
	if (strong > weak) != (strong.Compare(weak) == 1) {
		t.Error("Compare must agree with the < operator")
	}
}
