package tests

import (
	"encoding/json"
	"fmt"
	"testing"

	"texasholdem/internal/poker"
)

// ---------- HandVal (Aufzähltyp, Folie 5) ----------

func TestHandValOrderMatchesSlide(t *testing.T) {
	// Folie 5: HIGHCARD, ONEPAIR, TWOPAIRS, THREEOFAKIND, STRAIGHT, FLUSH,
	//          FULLHOUSE, POKER, STRAIGHTFLUSH, ROYALFLUSH, NOTVALID
	want := []struct {
		v    poker.HandVal
		num  int
		name string
	}{
		{poker.HighCard, 0, "High Card"},
		{poker.OnePair, 1, "One Pair"},
		{poker.TwoPairs, 2, "Two Pairs"},
		{poker.ThreeOfAKind, 3, "Three of a Kind"},
		{poker.Straight, 4, "Straight"},
		{poker.Flush, 5, "Flush"},
		{poker.FullHouse, 6, "Full House"},
		{poker.Poker, 7, "Poker"}, // Folie 2/3: Poker = 7
		{poker.StraightFlush, 8, "Straight Flush"},
		{poker.RoyalFlush, 9, "Royal Flush"},
		{poker.NotValid, 10, "Not Valid"},
	}
	for _, tt := range want {
		if int(tt.v) != tt.num {
			t.Errorf("%s has number %d, want %d", tt.name, tt.v, tt.num)
		}
		if tt.v.String() != tt.name {
			t.Errorf("HandVal(%d).String() = %q, want %q", tt.num, tt.v, tt.name)
		}
	}
	if poker.NumHandVals != 10 {
		t.Errorf("NumHandVals = %d, want 10 (without NotValid)", poker.NumHandVals)
	}
}

func TestHandValValid(t *testing.T) {
	for _, v := range poker.AllHandVals() {
		if !v.Valid() {
			t.Errorf("%s should be valid", v)
		}
	}
	if poker.NotValid.Valid() {
		t.Error("NotValid must not be valid")
	}
	if poker.HandVal(42).String() != "Not Valid" {
		t.Error("values beyond NotValid should print as Not Valid")
	}
}

func TestAllHandVals(t *testing.T) {
	all := poker.AllHandVals()
	if len(all) != poker.NumHandVals {
		t.Fatalf("len = %d", len(all))
	}
	for i, v := range all {
		if int(v) != i {
			t.Errorf("position %d holds %s", i, v)
		}
	}
	all[0] = poker.RoyalFlush
	if poker.AllHandVals()[0] != poker.HighCard {
		t.Error("AllHandVals must return a fresh slice")
	}
}

func TestHandValJSON(t *testing.T) {
	data, err := json.Marshal([]poker.HandVal{poker.Poker, poker.RoyalFlush})
	if err != nil || string(data) != `["Poker","Royal Flush"]` {
		t.Errorf("json = %s, %v", data, err)
	}
}

// ---------- HandValue (Norvig-Tupel, Folien 2–3) ----------

func TestHandValueTupleSlide3(t *testing.T) {
	// Folie 3: vier Asse und eine Dame als Kicker → <7, 14, 12>
	v := hand(t, "As Ah Ad Ac Qh").Value()
	if fmt.Sprint(v.Tuple()) != "[7 14 12]" {
		t.Errorf("Tuple() = %v, want [7 14 12]", v.Tuple())
	}
	if v.HandVal() != poker.Poker {
		t.Errorf("HandVal() = %s", v.HandVal())
	}
	if fmt.Sprint(v.Ranks()) != "[A Q]" {
		t.Errorf("Ranks() = %v", v.Ranks())
	}
	if v.String() != "Poker <7, 14, 12>" {
		t.Errorf("String() = %q", v.String())
	}
}

func TestHandValueTuples(t *testing.T) {
	tests := map[string]string{
		"As Ks Qs Js Ts": "[9 14]",          // Royal Flush
		"9h 8h 7h 6h 5h": "[8 9]",           // Straight Flush bis 9
		"Kc Kh Ks Tc Ts": "[6 13 10]",       // Full House Könige über Zehnen (Folie 11)
		"Qc 8c 6c 4c 3c": "[5 12 8 6 4 3]",  // Flush (Folie 15)
		"2d 3c 4s 5d 6c": "[4 6]",           // Straße bis 6 (Folie 17)
		"Ac 2d 3h 4s 5c": "[4 5]",           // Wheel: höchste Karte ist die 5
		"7c 7d 7h As Kc": "[3 7 14 13]",     // Drilling mit Kickern
		"6s 6c Tc Td Kd": "[2 10 6 13]",     // Zwei Paare (Folie 7/12)
		"Ac Ad 9h 7s 4c": "[1 14 9 7 4]",    // Paar
		"Ac Jd 9h 7s 4c": "[0 14 11 9 7 4]", // High Card
	}
	for h, want := range tests {
		if got := fmt.Sprint(hand(t, h).Value().Tuple()); got != want {
			t.Errorf("%s: tuple %s, want %s", h, got, want)
		}
	}
}

func TestHandValueCompare(t *testing.T) {
	strong := hand(t, "Ac Ad Ah Kc Kd").Value()
	weak := hand(t, "2c 3d 4h 5s 7c").Value()
	if strong.Compare(weak) != 1 || weak.Compare(strong) != -1 || strong.Compare(strong) != 0 {
		t.Error("Compare must return 1 / -1 / 0")
	}
	if !strong.Beats(weak) || weak.Beats(strong) || strong.Beats(strong) {
		t.Error("Beats is inconsistent with Compare")
	}
}

func TestHandValueNotValidIsWeakest(t *testing.T) {
	invalid := poker.NewEvaluator().Evaluate(cards("As Ks")) // zu wenige Karten → NotValid
	if invalid.HandVal() != poker.NotValid {
		t.Fatalf("expected NotValid, got %s", invalid.HandVal())
	}
	worst := hand(t, "7c 5d 4h 3s 2c").Value() // schlechteste mögliche Hand
	if invalid.Compare(worst) != -1 || worst.Compare(invalid) != 1 {
		t.Error("NotValid must lose against every valid hand")
	}
}

func TestHandValueJSON(t *testing.T) {
	data, err := json.Marshal(hand(t, "As Ah Ad Ac Qh").Value())
	if err != nil || string(data) != `{"handVal":"Poker","tuple":[7,14,12]}` {
		t.Errorf("json = %s, %v", data, err)
	}
}
