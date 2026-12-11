package tests

import (
	"fmt"
	"testing"

	"texasholdem/internal/poker"
)

func TestCardSetEmpty(t *testing.T) {
	var s poker.CardSet
	if s.Len() != 0 {
		t.Errorf("empty set has Len %d", s.Len())
	}
	if len(s.Cards()) != 0 {
		t.Error("empty set should have no cards")
	}
	if s.Contains(card("As")) {
		t.Error("empty set should not contain anything")
	}
	if poker.NewCardSet() != 0 {
		t.Error("NewCardSet() without cards should be empty")
	}
}

func TestCardSetWithAndContains(t *testing.T) {
	s := poker.CardSet(0).With(card("As")).With(card("2c"))
	if !s.Contains(card("As")) || !s.Contains(card("2c")) {
		t.Error("added cards must be contained")
	}
	if s.Contains(card("Ah")) || s.Contains(card("2d")) {
		t.Error("other cards must not be contained")
	}
	if s.Len() != 2 {
		t.Errorf("Len = %d, want 2", s.Len())
	}
}

func TestCardSetWithIsIdempotent(t *testing.T) {
	s := poker.NewCardSet(card("Kd"))
	if s.With(card("Kd")) != s || s.With(card("Kd")).Len() != 1 {
		t.Error("adding the same card twice must not change the set")
	}
}

func TestCardSetWithout(t *testing.T) {
	s := poker.NewCardSet(cards("As Kd 7c")...)
	s2 := s.Without(card("Kd"))
	if s2.Contains(card("Kd")) || s2.Len() != 2 {
		t.Errorf("Without failed: %v", s2.Cards())
	}
	if s2.Without(card("Qh")) != s2 {
		t.Error("removing a missing card must not change the set")
	}
}

func TestCardSetIsAValue(t *testing.T) {
	// With/Without liefern neue Mengen, das Original bleibt unverändert.
	orig := poker.NewCardSet(card("As"))
	_ = orig.With(card("Kd"))
	_ = orig.Without(card("As"))
	if orig.Len() != 1 || !orig.Contains(card("As")) {
		t.Error("With/Without must not modify the receiver")
	}
}

func TestNewCardSetRemovesDuplicates(t *testing.T) {
	s := poker.NewCardSet(cards("As As Kd As")...)
	if s.Len() != 2 {
		t.Errorf("Len = %d, want 2 (duplicates count once)", s.Len())
	}
}

func TestCardSetDetectsDuplicatesInList(t *testing.T) {
	// Üblicher Trick: Menge kleiner als Liste → es gab Duplikate.
	list := cards("As Kd 7c Kd")
	if poker.NewCardSet(list...).Len() == len(list) {
		t.Error("duplicate should be detected")
	}
}

func TestCardSetCardsAreSortedByIndex(t *testing.T) {
	s := poker.NewCardSet(cards("As 2c Kd 3h 2s")...)
	got := s.Cards()
	if fmt.Sprint(got) != "[2c 2s 3h Kd As]" {
		t.Errorf("Cards() = %v", got)
	}
	for i := 1; i < len(got); i++ {
		if got[i-1].Index() >= got[i].Index() {
			t.Errorf("not sorted at position %d: %v", i, got)
		}
	}
}

func TestCardSetFullDeck(t *testing.T) {
	full := poker.NewCardSet(poker.NewDeck().Cards()...)
	if full.Len() != poker.DeckSize {
		t.Fatalf("full set has %d cards", full.Len())
	}
	for _, c := range poker.NewDeck().Cards() {
		if !full.Contains(c) {
			t.Errorf("full set misses %s", c)
		}
	}
	if len(full.Cards()) != poker.DeckSize {
		t.Error("Cards() of full set should return 52 cards")
	}
}

func TestCardSetEachCardHasItsOwnBit(t *testing.T) {
	// Jede Karte allein ergibt eine Menge mit genau einem Element,
	// und keine zwei Karten ergeben dieselbe Menge.
	seen := map[poker.CardSet]poker.Card{}
	for _, c := range poker.NewDeck().Cards() {
		s := poker.NewCardSet(c)
		if s.Len() != 1 {
			t.Fatalf("set of %s has Len %d", c, s.Len())
		}
		if other, dup := seen[s]; dup {
			t.Fatalf("%s and %s use the same bit", c, other)
		}
		seen[s] = c
	}
}
