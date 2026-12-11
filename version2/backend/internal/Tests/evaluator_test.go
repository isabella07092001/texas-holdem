package tests

import (
	"fmt"
	"testing"

	"texasholdem/internal/poker"
)

// Der Evaluator muss das Interface erfüllen (wird beim Kompilieren geprüft).
var _ poker.HandEvaluator = poker.NewEvaluator()

func TestEvaluateCategories(t *testing.T) {
	ev := poker.NewEvaluator()
	tests := []struct {
		hand string
		want poker.HandVal
		note string
	}{
		{"As Ks Qs Js Ts", poker.RoyalFlush, "Royal Flush"},
		{"Ts Js Qs Ks As 2c 3c", poker.RoyalFlush, "Royal Flush mit 7 Karten"},
		{"9s Ts Js Qs Ks As 2c", poker.RoyalFlush, "Royal Flush schlägt K-hohen SF in derselben Farbe"},

		{"9h 8h 7h 6h 5h", poker.StraightFlush, "5 Karten"},
		{"5h 4h 3h 2h Ah Kd Kc", poker.StraightFlush, "Steel Wheel A-5"},
		{"5h 6h 7h 8h 9h Ts Jc", poker.StraightFlush, "SF schlägt höhere normale Straße"},
		{"4h 5h 6h 7h 8h Ah 2c", poker.StraightFlush, "6 Herz, davon 5 in Folge"},
		{"Ks Qs Js Ts 9s Ac", poker.StraightFlush, "Ass in anderer Farbe – kein Royal Flush"},

		{"9c 9d 9h 9s Ac", poker.Poker, "5 Karten"},
		{"9c 9d 9h 9s Ac Kd 2h", poker.Poker, "7 Karten"},
		{"9c 9d 9h 9s Kc Kd Kh", poker.Poker, "Poker + Drilling"},

		{"Kc Kd Kh 2s 2c", poker.FullHouse, "5 Karten"},
		{"Kc Kd Kh 2s 2c 3d 4h", poker.FullHouse, "7 Karten"},
		{"Kc Kd Kh 2s 2c 2d 4h", poker.FullHouse, "zwei Drillinge"},
		{"Kc Kd Kh Qc Qd 2h 2s", poker.FullHouse, "Drilling + zwei Paare"},

		{"Ah 9h 7h 4h 2h", poker.Flush, "5 Karten"},
		{"Ah 9h 7h 4h 2h Kd Kc", poker.Flush, "Flush schlägt Paar"},
		{"2h 4h 6h 8h Th 7c 9d", poker.Flush, "Flush und Straße, aber kein SF"},
		{"Ah Kh 9h 7h 4h 2h Qc", poker.Flush, "6 Karten einer Farbe (Folie: == 5 reicht nicht)"},
		{"Ah Kh 9h 7h 4h 3h 2h", poker.Flush, "7 Karten einer Farbe"},

		{"9c Td Jh Qs Kc", poker.Straight, "5 Karten"},
		{"Ac Kd Qh Js Tc", poker.Straight, "Broadway"},
		{"Ac 2d 3h 4s 5c", poker.Straight, "Wheel (Ass vorne im Ziffern-String)"},
		{"Ac 2d 3h 4s 5c Kd Kh", poker.Straight, "Wheel schlägt Paar"},
		{"4c 5d 6h 7s 8c 9d Kh", poker.Straight, "6 Karten in Folge"},
		{"7c 7d 8h 9s Tc Jd 2h", poker.Straight, "Straße mit Paar darin (Folie: \"12111\")"},
		{"5c 6d 6h 7s 7c 8d 9h", poker.Straight, "Straße mit zwei Paaren darin"},

		{"7c 7d 7h As Kc", poker.ThreeOfAKind, "5 Karten"},
		{"7c 7d 7h As Kc 2d 3h", poker.ThreeOfAKind, "7 Karten"},

		{"Ac Ad Kh Ks 2c", poker.TwoPairs, "5 Karten"},
		{"Ac Ad Kh Ks 2c 2d 7h", poker.TwoPairs, "drei Paare"},

		{"Ac Ad 9h 7s 4c", poker.OnePair, "5 Karten"},
		{"Ac Ad 9h 7s 4c 3d 2h", poker.OnePair, "7 Karten"},

		{"Ac Kd Qh Js 9c", poker.HighCard, "fast Broadway"},
		{"Ac Jd 9h 7s 4c 3d 2h", poker.HighCard, "7 Karten"},
		{"Qc Kd Ah 2s 3c", poker.HighCard, "keine Straße über das Ass hinweg"},
		{"Ah 9h 7h 4h 2c Kd Qc", poker.HighCard, "nur 4 Herz – kein Flush"},
		{"2c 3d 4h 5s 7c 8d 9h", poker.HighCard, "Lücke bei der 6"},
	}
	for _, tt := range tests {
		if got := ev.Evaluate(cards(tt.hand)).HandVal(); got != tt.want {
			t.Errorf("%s (%s): got %s, want %s", tt.hand, tt.note, got, tt.want)
		}
	}
}

func TestEvaluateLadder(t *testing.T) {
	// Je eine Hand pro HandVal, aufsteigend: jede muss die vorige schlagen.
	ev := poker.NewEvaluator()
	ladder := []string{
		"Ac Kd Qh Js 9c", // High Card
		"2c 2d 3h 4s 6c", // One Pair
		"2c 2d 3h 3s 4c", // Two Pairs
		"2c 2d 2h 3s 4c", // Three of a Kind
		"Ac 2d 3h 4s 5c", // Straight
		"2h 3h 4h 5h 7h", // Flush
		"2c 2d 2h 3s 3c", // Full House
		"2c 2d 2h 2s 3c", // Poker
		"Ah 2h 3h 4h 5h", // Straight Flush
		"Ah Kh Qh Jh Th", // Royal Flush
	}
	for i := 1; i < len(ladder); i++ {
		lower, higher := ev.Evaluate(cards(ladder[i-1])), ev.Evaluate(cards(ladder[i]))
		if !higher.Beats(lower) {
			t.Errorf("%q (%s) should beat %q (%s)", ladder[i], higher, ladder[i-1], lower)
		}
		if int(higher.HandVal()) != i {
			t.Errorf("%q has HandVal %d, want %d", ladder[i], higher.HandVal(), i)
		}
	}
}

func TestEvaluateTieBreakers(t *testing.T) {
	ev := poker.NewEvaluator()
	tests := []struct{ stronger, weaker, why string }{
		{"Ks Qs Js Ts 9s", "Qs Js Ts 9s 8s", "SF: höhere Karte"},
		{"6h 5h 4h 3h 2h", "5h 4h 3h 2h Ah", "6-hoher SF schlägt Steel Wheel"},
		{"9c 9d 9h 9s Ac", "9c 9d 9h 9s Kc", "Poker: Kicker"},
		{"Tc Td Th Ts 2c", "9c 9d 9h 9s Ac", "Poker: höherer Vierling vor Kicker"},
		{"3c 3d 3h 2c 2d", "2c 2d 2h Ac Ad", "Full House: Drilling vor Paar"},
		{"Kc Kd Kh Ac Ad", "Kc Kd Kh Qc Qd", "Full House: Paar"},
		{"Ah Kh 9h 7h 4h", "Ah Kh 9h 7h 3h", "Flush: fünfte Karte"},
		{"Ah 3h 4h 5h 6h", "Kh Qh Jh 9h 8h", "Flush: höchste Karte zuerst"},
		{"Ac Kd Qh Js Tc", "Kd Qh Js Tc 9c", "Broadway schlägt K-hohe Straße"},
		{"6c 2d 3h 4s 5c", "Ac 2d 3h 4s 5c", "6-hohe Straße schlägt Wheel"},
		{"7c 7d 7h Ac 2d", "7c 7d 7h Kc Qd", "Drilling: erster Kicker"},
		{"7c 7d 7h Ac 3d", "7c 7d 7h Ac 2d", "Drilling: zweiter Kicker"},
		{"Ac Ad 2c 2d 3h", "Kc Kd Qc Qd Jh", "Zwei Paare: hohes Paar zuerst"},
		{"Ac Ad Qc Qd 2h", "Ac Ad Jc Jd Kh", "Zwei Paare: zweites Paar vor Kicker"},
		{"Ac Ad Kh Ks Qc", "Ac Ad Kh Ks Jc", "Zwei Paare: Kicker"},
		{"Ac Ad Kh Ks 2c 2d Qh", "Ac Ad Kh Ks 2c 2d Jh", "drei Paare: Kicker entscheidet"},
		{"Ac Ad Kh 9s 4c", "Ac Ad Kh 9s 3c", "Paar: dritter Kicker"},
		{"2c 2d 3h 4s 5c", "Ac Kd Qh Js 9c", "kleinstes Paar schlägt beste High Card"},
		{"Ac Jd 9h 7s 4c", "Ac Jd 9h 7s 3c", "High Card: fünfte Karte"},
		{"Kc Kd Kh Qc Qd Qh 2s", "Kc Kd Kh Jc Jd Jh As", "zwei Drillinge: zweiter als Paar"},
		{"2c 2d 2h 2s 3c", "Ac Ad Ah Kd Kc", "Poker schlägt Full House"},
	}
	for _, tt := range tests {
		a, b := ev.Evaluate(cards(tt.stronger)), ev.Evaluate(cards(tt.weaker))
		if a.Compare(b) != 1 {
			t.Errorf("%s: %q (%s) should beat %q (%s)", tt.why, tt.stronger, a, tt.weaker, b)
		}
	}
}

// Unwichtige Karten dürfen den Wert nicht verändern: Die 7-Karten-Hand
// muss genau so viel wert sein wie ihre beste 5-Karten-Hand.
func TestEvaluateEqualHands(t *testing.T) {
	ev := poker.NewEvaluator()
	tests := []struct{ seven, five, why string }{
		{"Kc Kd Kh Qc Qd 2h 2s", "Ks Kd Kh Qh Qs", "Full House nimmt das höhere Paar"},
		{"Kc Kd Kh 2s 2c 2d 4h", "Kc Kd Kh 2s 2c", "zweiter Drilling zählt als Paar"},
		{"Ah Kh 9h 7h 4h 2h Qc", "Ah Kh 9h 7h 4h", "Flush nimmt die fünf höchsten"},
		{"9c 9d 9h 9s Kc Kd 2h", "9c 9d 9h 9s Kh", "Poker: Kicker K"},
		{"Ac Ad Kh Ks 5c 5d 9h", "Ac Ad Kh Ks 9h", "drei Paare: Kicker 9 statt 5"},
		{"4c 5d 6h 7s 8c 9d Kh", "5d 6h 7s 8c 9d", "6er-Folge: höhere Straße"},
		{"Ac 2d 3h 4s 5c Kd Qh", "5c 4s 3h 2d Ac", "Wheel"},
		{"5h 6h 7h 8h 9h Ts Jc", "5h 6h 7h 8h 9h", "SF statt höherer Straße"},
		{"7c 7d 7h As Kc 2d 3h", "7c 7d 7h As Kc", "Drilling mit A K"},
		{"Ac Jd 9h 7s 4c 3d 2h", "Ac Jd 9h 7s 4c", "High Card: 3 und 2 fallen weg"},
	}
	for _, tt := range tests {
		if a, b := ev.Evaluate(cards(tt.seven)), ev.Evaluate(cards(tt.five)); a != b {
			t.Errorf("%s: %q = %s, %q = %s", tt.why, tt.seven, a, tt.five, b)
		}
	}
}

func TestEvaluateSplitAndSuits(t *testing.T) {
	ev := poker.NewEvaluator()
	board := "As Ks Qs Js Ts"
	if ev.Evaluate(cards("2c 3d "+board)) != ev.Evaluate(cards("4c 5d "+board)) {
		t.Error("both players play the board – must be equal")
	}
	if ev.Evaluate(cards("Ac Ad Kh 9s 4c")) != ev.Evaluate(cards("Ah As Kc 9d 4h")) {
		t.Error("suits must not matter without a flush")
	}
}

func TestEvaluateWrongSizeIsNotValid(t *testing.T) {
	ev := poker.NewEvaluator()
	for _, s := range []string{"", "As", "As Ks Qs Js", "As Ks Qs Js Ts 9s 8s 7s"} {
		if v := ev.Evaluate(cards(s)); v.HandVal() != poker.NotValid {
			t.Errorf("%d cards: got %s, want Not Valid", len(cards(s)), v.HandVal())
		}
	}
}

func TestEvaluateMatchesHand(t *testing.T) {
	ev := poker.NewEvaluator()
	rng := newRNG(9)
	for i := 0; i < 2000; i++ {
		cs := randomCards(rng, 7)
		h, err := poker.NewHand(cs...)
		if err != nil {
			t.Fatal(err)
		}
		if ev.Evaluate(cs) != h.Value() {
			t.Fatalf("%v: Evaluator and Hand disagree", cs)
		}
	}
}

func TestEvaluateIgnoresCardOrder(t *testing.T) {
	ev := poker.NewEvaluator()
	rng := newRNG(11)
	for i := 0; i < 2000; i++ {
		cs := randomCards(rng, 7)
		want := ev.Evaluate(cs)
		shuffled := append([]poker.Card(nil), cs...)
		rng.Shuffle(len(shuffled), func(a, b int) { shuffled[a], shuffled[b] = shuffled[b], shuffled[a] })
		if got := ev.Evaluate(shuffled); got != want {
			t.Fatalf("order changed result: %v → %s, %v → %s", cs, want, shuffled, got)
		}
	}
}

func TestEvaluateDoesNotModifyInput(t *testing.T) {
	cs := cards("Ac Kd 9h 7s 4c 3d 2h")
	before := fmt.Sprint(cs)
	poker.NewEvaluator().Evaluate(cs)
	if fmt.Sprint(cs) != before {
		t.Error("Evaluate must not change the input")
	}
}

// TestEvaluateMatchesReference vergleicht den 2D-Array-Evaluator mit dem völlig
// unabhängigen Referenz-Evaluator (Sortieren und Gruppieren, alle 5er-Kombinationen)
// für zufällige 5-, 6- und 7-Karten-Hände.
func TestEvaluateMatchesReference(t *testing.T) {
	ev := poker.NewEvaluator()
	rng := newRNG(42)
	for n := 5; n <= 7; n++ {
		for i := 0; i < 10000; i++ {
			cs := randomCards(rng, n)
			got, want := ev.Evaluate(cs).Tuple(), referenceBest(cs)
			if !equalTuples(got, want) {
				t.Fatalf("%v: 2D array %v, reference %v", cs, got, want)
			}
		}
	}
}

func BenchmarkEvaluate5(b *testing.B) {
	ev := poker.NewEvaluator()
	cs := cards("Ac Kd 9h 7s 4c")
	for i := 0; i < b.N; i++ {
		ev.Evaluate(cs)
	}
}

func BenchmarkEvaluate7(b *testing.B) {
	ev := poker.NewEvaluator()
	cs := cards("Ac Kd 9h 7s 4c 3d 2h")
	for i := 0; i < b.N; i++ {
		ev.Evaluate(cs)
	}
}

func BenchmarkHandBestFive(b *testing.B) {
	for i := 0; i < b.N; i++ {
		h, _ := poker.NewHand(cards("Ac Kd 9h 7s 4c 3d 2h")...)
		h.BestFive()
	}
}
