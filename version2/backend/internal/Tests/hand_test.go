package tests

import (
	"fmt"
	"strings"
	"testing"

	"texasholdem/internal/poker"
)

// Tests für die Klasse Hand (Folien 6–7, 11–19).

func TestNewHandSizes(t *testing.T) {
	for n := 0; n <= 9; n++ {
		_, err := poker.NewHand(poker.NewDeck().Cards()[:n]...)
		valid := n >= poker.MinHandSize && n <= poker.MaxHandSize
		if valid != (err == nil) {
			t.Errorf("%d cards: err = %v", n, err)
		}
	}
}

func TestNewHandRejectsDuplicatesAndInvalidCards(t *testing.T) {
	if _, err := poker.NewHand(cards("As As Kd Qh Jc")...); err == nil {
		t.Error("duplicate card should be rejected")
	}
	if _, err := poker.NewHand(append(cards("As Kd Qh Jc"), poker.Card{})...); err == nil {
		t.Error("invalid zero card should be rejected")
	}
}

func TestHandAccessors(t *testing.T) {
	h := hand(t, "Kc Kh Ks Tc Ts 2d 3h")
	if h.Size() != 7 {
		t.Errorf("Size() = %d", h.Size())
	}
	got := h.Cards()
	if fmt.Sprint(got) != "[Kc Kh Ks Tc Ts 2d 3h]" {
		t.Errorf("Cards() = %v", got)
	}
	got[0] = card("As")
	if h.Cards()[0] != card("Kc") {
		t.Error("Cards() must return a copy")
	}
	calc := h.CardsCalculator()
	calc[0][0] = 99
	if h.CardsCalculator()[0][0] != 0 {
		t.Error("CardsCalculator() must return a copy")
	}
}

// Folie 7: das Hand-Objekt 6♠ 6♣ 10♣ 10♦ K♦ hat handVal TWOPAIRS.
func TestHandSlide7TwoPairs(t *testing.T) {
	if got := hand(t, "6s 6c Tc Td Kd").HandVal(); got != poker.TwoPairs {
		t.Errorf("HandVal() = %s, want Two Pairs", got)
	}
}

func TestHandSlideExamples(t *testing.T) {
	tests := []struct {
		slide int
		hand  string
		want  poker.HandVal
	}{
		{3, "As Ah Ad Ac Qh", poker.Poker},
		{4, "Tc Jc Qc Kc Ac", poker.RoyalFlush},
		{4, "5s 6s 7s 8s 9s", poker.StraightFlush},
		{4, "Kh Kd Ks 9s 9d", poker.FullHouse},
		{4, "6h 8h Qh Kh Ah", poker.Flush},
		{4, "7h 8h 9s Td Jc", poker.Straight},
		{7, "6s 6c Tc Td Kd", poker.TwoPairs},
		{11, "Kc Kh Ks Tc Ts", poker.FullHouse},
		{13, "8c 8d 8h 8s Qc", poker.Poker},
		{15, "Qc 8c 6c 4c 3c", poker.Flush},
		{17, "2d 3c 4s 5d 6c", poker.Straight},
		{19, "5c 6c 7c 8c 9c", poker.StraightFlush},
	}
	for _, tt := range tests {
		if got := hand(t, tt.hand).HandVal(); got != tt.want {
			t.Errorf("slide %d, %s: got %s, want %s", tt.slide, tt.hand, got, tt.want)
		}
	}
}

func TestHandValIsStable(t *testing.T) {
	// getHandVal() berechnet einmal und liefert danach immer denselben Wert.
	h := hand(t, "Kc Kh Ks Tc Ts")
	first, firstValue := h.HandVal(), h.Value()
	for i := 0; i < 3; i++ {
		if h.HandVal() != first || h.Value() != firstValue {
			t.Fatal("HandVal/Value changed between calls")
		}
	}
	if first == poker.NotValid {
		t.Error("a valid hand must not stay NotValid")
	}
}

func TestHandCompareTo(t *testing.T) {
	fh := hand(t, "Kc Kh Ks Tc Ts")
	flush := hand(t, "Qc 8c 6c 4c 3c")
	if fh.CompareTo(flush) != 1 || flush.CompareTo(fh) != -1 || fh.CompareTo(fh) != 0 {
		t.Error("CompareTo is wrong")
	}
	same := hand(t, "Kd Kh Ks Td Tc") // gleiche Ränge, andere Farben
	if fh.CompareTo(same) != 0 {
		t.Error("equal hands must compare as 0 (split)")
	}
}

func TestHandString(t *testing.T) {
	s := hand(t, "Kc Kh Ks Tc Ts").String()
	if s != "[Kc Kh Ks Tc Ts] Full House <6, 13, 10>" {
		t.Errorf("String() = %q", s)
	}
}

func TestHandBestFive(t *testing.T) {
	tests := []struct{ hand, want string }{
		{"Kh Ks 7h 7d 7c 2s 9c", "7c 7d 7h Kh Ks"}, // Full House
		{"Ts Js Qs Ks As 2c 3c", "Ts Js Qs Ks As"}, // Royal Flush
		{"5c 6d 6h 7s 8c 9d 2h", "5c 6d 7s 8c 9d"}, // Straße, Paar spielt nicht
		{"Ah Kh 9h 7h 4h 2h Qc", "Ah Kh 9h 7h 4h"}, // 6 Herz → die 5 höchsten
		{"Ac Ad Kh Ks 5c 5d 9h", "Ac Ad Kh Ks 9h"}, // drei Paare
		{"2c 3d 4h 5s 7c", "2c 3d 4h 5s 7c"},       // 5 Karten → die Hand selbst
	}
	for _, tt := range tests {
		h := hand(t, tt.hand)
		best := h.BestFive()
		if len(best) != 5 || poker.NewCardSet(best...) != poker.NewCardSet(cards(tt.want)...) {
			t.Errorf("%s: BestFive() = %v, want %s", tt.hand, best, tt.want)
		}
		five := hand(t, strings.Trim(fmt.Sprint(best), "[]"))
		if five.Value() != h.Value() {
			t.Errorf("%s: best five %v have value %s, hand has %s", tt.hand, best, five.Value(), h.Value())
		}
	}
}
