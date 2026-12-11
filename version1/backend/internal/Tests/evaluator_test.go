package tests

import (
	"testing"

	"texasholdem/internal/poker"
)

// Der Evaluator muss das Interface erfüllen (wird beim Kompilieren geprüft).
var _ poker.HandEvaluator = poker.NewEvaluator()

// ---------- Kategorien erkennen ----------

func TestEvaluateCategories(t *testing.T) {
	ev := poker.NewEvaluator()
	tests := []struct {
		hand string
		want poker.HandCategory
		note string
	}{
		// Straight Flush
		{"As Ks Qs Js Ts", poker.StraightFlush, "Royal Flush"},
		{"9h 8h 7h 6h 5h", poker.StraightFlush, "5 Karten"},
		{"5h 4h 3h 2h Ah Kd Kc", poker.StraightFlush, "Steel Wheel A-5"},
		{"5h 6h 7h 8h 9h Ts Jc", poker.StraightFlush, "SF schlägt höhere normale Straße"},
		{"4h 5h 6h 7h 8h Ah 2c", poker.StraightFlush, "6 Herz, davon 5 in Folge"},

		// Vierling
		{"9c 9d 9h 9s Ac", poker.FourOfAKind, "5 Karten"},
		{"9c 9d 9h 9s Ac Kd 2h", poker.FourOfAKind, "7 Karten"},
		{"9c 9d 9h 9s Kc Kd Kh", poker.FourOfAKind, "Vierling + Drilling"},

		// Full House
		{"Kc Kd Kh 2s 2c", poker.FullHouse, "5 Karten"},
		{"Kc Kd Kh 2s 2c 3d 4h", poker.FullHouse, "7 Karten"},
		{"Kc Kd Kh 2s 2c 2d 4h", poker.FullHouse, "zwei Drillinge"},
		{"Kc Kd Kh Qc Qd 2h 2s", poker.FullHouse, "Drilling + zwei Paare"},

		// Flush
		{"Ah 9h 7h 4h 2h", poker.Flush, "5 Karten"},
		{"Ah 9h 7h 4h 2h Kd Kc", poker.Flush, "Flush schlägt Paar"},
		{"2h 4h 6h 8h Th 7c 9d", poker.Flush, "Flush und Straße, aber kein SF"},
		{"Ah Kh 9h 7h 4h 2h Qc", poker.Flush, "6 Karten einer Farbe"},

		// Straße
		{"9c Td Jh Qs Kc", poker.Straight, "5 Karten"},
		{"Ac Kd Qh Js Tc", poker.Straight, "Broadway"},
		{"Ac 2d 3h 4s 5c", poker.Straight, "Wheel"},
		{"Ac 2d 3h 4s 5c Kd Kh", poker.Straight, "Wheel schlägt Paar"},
		{"4c 5d 6h 7s 8c 9d Kh", poker.Straight, "6 Karten in Folge"},
		{"7c 7d 8h 9s Tc Jd 2h", poker.Straight, "Straße mit Paar darin"},

		// Drilling
		{"7c 7d 7h As Kc", poker.ThreeOfAKind, "5 Karten"},
		{"7c 7d 7h As Kc 2d 3h", poker.ThreeOfAKind, "7 Karten"},

		// Zwei Paare
		{"Ac Ad Kh Ks 2c", poker.TwoPair, "5 Karten"},
		{"Ac Ad Kh Ks 2c 2d 7h", poker.TwoPair, "drei Paare"},

		// Ein Paar
		{"Ac Ad 9h 7s 4c", poker.OnePair, "5 Karten"},
		{"Ac Ad 9h 7s 4c 3d 2h", poker.OnePair, "7 Karten"},

		// High Card
		{"Ac Kd Qh Js 9c", poker.HighCard, "fast Broadway"},
		{"Ac Jd 9h 7s 4c 3d 2h", poker.HighCard, "7 Karten"},
		{"Qc Kd Ah 2s 3c", poker.HighCard, "keine Straße über das Ass hinweg"},
		{"Ah 9h 7h 4h 2c Kd Qc", poker.HighCard, "nur 4 Herz – kein Flush"},
		{"2c 3d 4h 5s 7c 8d 9h", poker.HighCard, "Lücke bei der 6 – keine Straße"},
	}
	for _, tt := range tests {
		if got := ev.Evaluate(cards(tt.hand)).Category(); got != tt.want {
			t.Errorf("%s (%s): got %s, want %s", tt.hand, tt.note, got, tt.want)
		}
	}
}

// ---------- Vergleiche zwischen Händen ----------

func TestEvaluateCategoryOrder(t *testing.T) {
	// Je eine Hand pro Kategorie, aufsteigend sortiert: jede muss die vorige schlagen.
	ev := poker.NewEvaluator()
	ladder := []string{
		"Ac Kd Qh Js 9c", // High Card (beste mögliche)
		"2c 2d 3h 4s 6c", // One Pair (schwächstes)
		"2c 2d 3h 3s 4c", // Two Pair
		"2c 2d 2h 3s 4c", // Three of a Kind
		"Ac 2d 3h 4s 5c", // Straight (Wheel)
		"2h 3h 4h 5h 7h", // Flush
		"2c 2d 2h 3s 3c", // Full House
		"2c 2d 2h 2s 3c", // Four of a Kind
		"Ah 2h 3h 4h 5h", // Straight Flush (Steel Wheel)
	}
	for i := 1; i < len(ladder); i++ {
		lower, higher := ev.Evaluate(cards(ladder[i-1])), ev.Evaluate(cards(ladder[i]))
		if higher <= lower {
			t.Errorf("%q (%s) should beat %q (%s)", ladder[i], higher, ladder[i-1], lower)
		}
	}
}

func TestEvaluateTieBreakers(t *testing.T) {
	ev := poker.NewEvaluator()
	tests := []struct {
		stronger, weaker, why string
	}{
		{"As Ks Qs Js Ts", "Ks Qs Js Ts 9s", "Royal Flush schlägt K-hohen Straight Flush"},
		{"6h 5h 4h 3h 2h", "5h 4h 3h 2h Ah", "6-hoher SF schlägt Steel Wheel"},
		{"9c 9d 9h 9s Ac", "9c 9d 9h 9s Kc", "Vierling: Kicker entscheidet"},
		{"Tc Td Th Ts 2c", "9c 9d 9h 9s Ac", "Vierling: höherer Vierling schlägt besseren Kicker"},
		{"3c 3d 3h 2c 2d", "2c 2d 2h Ac Ad", "Full House: Drilling vor Paar"},
		{"Kc Kd Kh Ac Ad", "Kc Kd Kh Qc Qd", "Full House: bei gleichem Drilling das Paar"},
		{"Ah Kh 9h 7h 4h", "Ah Kh 9h 7h 3h", "Flush: fünfte Karte entscheidet"},
		{"Ah 3h 4h 5h 6h", "Kh Qh Jh 9h 8h", "Flush: höchste Karte zuerst"},
		{"Ac Kd Qh Js Tc", "Kd Qh Js Tc 9c", "Broadway schlägt K-hohe Straße"},
		{"6c 2d 3h 4s 5c", "Ac 2d 3h 4s 5c", "6-hohe Straße schlägt Wheel"},
		{"7c 7d 7h Ac 2d", "7c 7d 7h Kc Qd", "Drilling: erster Kicker"},
		{"7c 7d 7h Ac 3d", "7c 7d 7h Ac 2d", "Drilling: zweiter Kicker"},
		{"Ac Ad 2c 2d 3h", "Kc Kd Qc Qd Jh", "Zwei Paare: hohes Paar zuerst"},
		{"Ac Ad Qc Qd 2h", "Ac Ad Jc Jd Kh", "Zwei Paare: zweites Paar vor Kicker"},
		{"Ac Ad Kh Ks Qc", "Ac Ad Kh Ks Jc", "Zwei Paare: Kicker"},
		{"Ac Ad Kh Ks 2c 2d Qh", "Ac Ad Kh Ks 2c 2d Jh", "drei Paare: drittes Paar zählt nicht, Kicker schon"},
		{"Ac Ad Kh 9s 4c", "Ac Ad Kh 9s 3c", "Paar: dritter Kicker"},
		{"2c 2d 3h 4s 5c", "Ac Kd Qh Js 9c", "Paar Zweien schlägt beste High Card"},
		{"Ac Jd 9h 7s 4c", "Ac Jd 9h 7s 3c", "High Card: fünfte Karte"},
		{"Kc Kd Kh Qc Qd Qh 2s", "Kc Kd Kh Jc Jd Jh As", "zwei Drillinge: zweiter Drilling als Paar"},
		{"2c 2d 2h 2s 3c", "Ac Ad Ah Kd Kc", "Vierling schlägt Full House"},
	}
	for _, tt := range tests {
		a, b := ev.Evaluate(cards(tt.stronger)), ev.Evaluate(cards(tt.weaker))
		if a <= b {
			t.Errorf("%s: %q (%s) should beat %q (%s)", tt.why, tt.stronger, hex(a), tt.weaker, hex(b))
		}
	}
}

// TestEvaluateEqualHands prüft, dass unwichtige Karten den Wert nicht verändern:
// Die 7-Karten-Hand muss genau so viel wert sein wie ihre beste 5-Karten-Hand.
func TestEvaluateEqualHands(t *testing.T) {
	ev := poker.NewEvaluator()
	tests := []struct {
		seven, five, why string
	}{
		{"Kc Kd Kh Qc Qd 2h 2s", "Ks Kd Kh Qh Qs", "Full House nimmt das höhere Paar"},
		{"Kc Kd Kh 2s 2c 2d 4h", "Kc Kd Kh 2s 2c", "zweiter Drilling zählt als Paar"},
		{"Ah Kh 9h 7h 4h 2h Qc", "Ah Kh 9h 7h 4h", "Flush nimmt die fünf höchsten"},
		{"9c 9d 9h 9s Kc Kd 2h", "9c 9d 9h 9s Kh", "Vierling: Kicker ist der König"},
		{"Ac Ad Kh Ks 5c 5d 9h", "Ac Ad Kh Ks 9h", "drei Paare: Kicker 9 statt 5"},
		{"4c 5d 6h 7s 8c 9d Kh", "5d 6h 7s 8c 9d", "6er-Folge: höhere Straße"},
		{"Ac 2d 3h 4s 5c Kd Qh", "5c 4s 3h 2d Ac", "Wheel"},
		{"5h 6h 7h 8h 9h Ts Jc", "5h 6h 7h 8h 9h", "SF statt höherer Straße"},
		{"7c 7d 7h As Kc 2d 3h", "7c 7d 7h As Kc", "Drilling mit A K"},
		{"Ac Jd 9h 7s 4c 3d 2h", "Ac Jd 9h 7s 4c", "High Card: 3 und 2 fallen weg"},
	}
	for _, tt := range tests {
		if a, b := ev.Evaluate(cards(tt.seven)), ev.Evaluate(cards(tt.five)); a != b {
			t.Errorf("%s: %q = %s, %q = %s", tt.why, tt.seven, hex(a), tt.five, hex(b))
		}
	}
}

func TestEvaluateSplitPot(t *testing.T) {
	// Board spielt für beide Spieler: gleicher Wert → Split.
	ev := poker.NewEvaluator()
	board := "As Ks Qs Js Ts"
	a := ev.Evaluate(cards("2c 3d " + board))
	b := ev.Evaluate(cards("4c 5d " + board))
	if a != b {
		t.Error("both players play the board – must be equal")
	}
	// Gleiche Hand in anderen Farben ist ebenfalls gleich stark.
	if ev.Evaluate(cards("Ac Ad Kh 9s 4c")) != ev.Evaluate(cards("Ah As Kc 9d 4h")) {
		t.Error("suits must not matter without a flush")
	}
}

func TestEvaluateIgnoresCardOrder(t *testing.T) {
	ev := poker.NewEvaluator()
	rng := newRNG(11)
	for i := 0; i < 2000; i++ {
		hand := randomCards(rng, 7)
		want := ev.Evaluate(hand)
		shuffled := append([]poker.Card(nil), hand...)
		rng.Shuffle(len(shuffled), func(a, b int) { shuffled[a], shuffled[b] = shuffled[b], shuffled[a] })
		if got := ev.Evaluate(shuffled); got != want {
			t.Fatalf("order changed result: %v → %s, %v → %s", hand, hex(want), shuffled, hex(got))
		}
	}
}

func TestEvaluateDoesNotModifyInput(t *testing.T) {
	ev := poker.NewEvaluator()
	hand := cards("Ac Kd 9h 7s 4c 3d 2h")
	before := append([]poker.Card(nil), hand...)
	ev.Evaluate(hand)
	for i := range hand {
		if hand[i] != before[i] {
			t.Fatal("Evaluate must not change the input slice")
		}
	}
}

// ---------- BestHand ----------

func TestBestHandReturnsBestFive(t *testing.T) {
	ev := poker.NewEvaluator()
	best, value, err := ev.BestHand(cards("Kh Ks 7h 7d 7c 2s 9c"))
	if err != nil {
		t.Fatal(err)
	}
	if value.Category() != poker.FullHouse {
		t.Errorf("category = %s", value.Category())
	}
	got := poker.NewCardSet(best...)
	want := poker.NewCardSet(cards("Kh Ks 7h 7d 7c")...)
	if got != want {
		t.Errorf("best five = %v", best)
	}
}

func TestBestHandWithFiveCards(t *testing.T) {
	ev := poker.NewEvaluator()
	hand := cards("2c 7d 9h Js Kc")
	best, value, err := ev.BestHand(hand)
	if err != nil {
		t.Fatal(err)
	}
	if len(best) != 5 || poker.NewCardSet(best...) != poker.NewCardSet(hand...) {
		t.Errorf("with 5 cards, the best hand is the input itself, got %v", best)
	}
	if value != ev.Evaluate(hand) {
		t.Error("value must equal Evaluate")
	}
}

func TestBestHandErrors(t *testing.T) {
	ev := poker.NewEvaluator()
	for _, tt := range []struct{ hand, why string }{
		{"", "keine Karten"},
		{"As Ks Qs Js", "nur 4 Karten"},
		{"As Ks Qs Js Ts 9s 8s 7s", "8 Karten"},
		{"As Ks Qs Js As", "doppelte Karte"},
		{"As As Qs Js Ts 2c 3d", "doppelte Karte bei 7 Karten"},
	} {
		if _, _, err := ev.BestHand(cards(tt.hand)); err == nil {
			t.Errorf("%s: expected error", tt.why)
		}
	}
}

// TestBestHandMatchesEvaluate ist die wichtigste Gegenprobe: BestHand probiert
// alle Kombinationen aus (einfach und kaum falsch zu machen), Evaluate nimmt
// Abkürzungen. Für zufällige 5-, 6- und 7-Karten-Hände müssen beide übereinstimmen.
func TestBestHandMatchesEvaluate(t *testing.T) {
	ev := poker.NewEvaluator()
	rng := newRNG(42)
	for n := 5; n <= 7; n++ {
		for i := 0; i < 10000; i++ {
			hand := randomCards(rng, n)
			best, bestValue, err := ev.BestHand(hand)
			if err != nil {
				t.Fatal(err)
			}
			if got := ev.Evaluate(hand); got != bestValue {
				t.Fatalf("%v: Evaluate=%s (%s), BestHand=%s (%s) %v", hand, hex(got), got, hex(bestValue), bestValue, best)
			}
			// Die gelieferten 5 Karten müssen aus der Hand stammen und genau diesen Wert haben.
			input := poker.NewCardSet(hand...)
			for _, c := range best {
				if !input.Contains(c) {
					t.Fatalf("BestHand returned %s which is not in %v", c, hand)
				}
			}
			if len(best) != 5 || poker.NewCardSet(best...).Len() != 5 || ev.Evaluate(best) != bestValue {
				t.Fatalf("BestHand returned invalid five cards %v", best)
			}
		}
	}
}

// ---------- Vollständigkeit ----------

// TestCategoryFrequencies bewertet alle C(52,5) = 2.598.960 möglichen 5-Karten-Hände
// und vergleicht die Anzahl je Kategorie mit den bekannten Werten der Kombinatorik.
func TestCategoryFrequencies(t *testing.T) {
	if testing.Short() {
		t.Skip("slow: evaluates all 2,598,960 hands")
	}
	ev := poker.NewEvaluator()
	deck := poker.NewDeck().Cards()
	var counts [poker.NumCategories]int
	hand := make([]poker.Card, 5)
	forEachCombination(len(deck), 5, func(idx []int) {
		for i, j := range idx {
			hand[i] = deck[j]
		}
		counts[ev.Evaluate(hand).Category()]++
	})
	want := [poker.NumCategories]int{
		1302540, // High Card
		1098240, // One Pair
		123552,  // Two Pair
		54912,   // Three of a Kind
		10200,   // Straight
		5108,    // Flush
		3744,    // Full House
		624,     // Four of a Kind
		40,      // Straight Flush
	}
	for c := range counts {
		if counts[c] != want[c] {
			t.Errorf("%s: got %d, want %d", poker.HandCategory(c), counts[c], want[c])
		}
	}
}

// TestDistinctHandValues: Unter allen 5-Karten-Händen gibt es genau 7.462
// verschiedene Stärken (bekannte Zahl). Das prüft, dass der Evaluator weder
// gleich starke Hände unterscheidet noch verschiedene zusammenwirft.
func TestDistinctHandValues(t *testing.T) {
	if testing.Short() {
		t.Skip("slow: evaluates all 2,598,960 hands")
	}
	ev := poker.NewEvaluator()
	deck := poker.NewDeck().Cards()
	seen := make(map[poker.HandValue]struct{})
	hand := make([]poker.Card, 5)
	forEachCombination(len(deck), 5, func(idx []int) {
		for i, j := range idx {
			hand[i] = deck[j]
		}
		seen[ev.Evaluate(hand)] = struct{}{}
	})
	if len(seen) != 7462 {
		t.Errorf("got %d distinct hand values, want 7462", len(seen))
	}
}

// ---------- Benchmarks ----------

func BenchmarkEvaluate5(b *testing.B) {
	ev := poker.NewEvaluator()
	hand := cards("Ac Kd 9h 7s 4c")
	for i := 0; i < b.N; i++ {
		ev.Evaluate(hand)
	}
}

func BenchmarkEvaluate7(b *testing.B) {
	ev := poker.NewEvaluator()
	hand := cards("Ac Kd 9h 7s 4c 3d 2h")
	for i := 0; i < b.N; i++ {
		ev.Evaluate(hand)
	}
}

func BenchmarkBestHand7(b *testing.B) {
	ev := poker.NewEvaluator()
	hand := cards("Ac Kd 9h 7s 4c 3d 2h")
	for i := 0; i < b.N; i++ {
		_, _, _ = ev.BestHand(hand)
	}
}
