package tests

import (
	"fmt"
	"testing"

	"texasholdem/internal/poker"
)

func TestDeckSizeConstant(t *testing.T) {
	if poker.DeckSize != 52 {
		t.Errorf("DeckSize = %d", poker.DeckSize)
	}
}

func TestNewDeckHas52UniqueCards(t *testing.T) {
	d := poker.NewDeck()
	if d.Len() != 52 {
		t.Fatalf("Len = %d", d.Len())
	}
	if poker.NewCardSet(d.Cards()...).Len() != 52 {
		t.Error("deck contains duplicates")
	}
	for _, c := range d.Cards() {
		if !c.IsValid() {
			t.Errorf("invalid card %v in deck", c)
		}
	}
}

func TestNewDeckIsSorted(t *testing.T) {
	all := poker.NewDeck().Cards()
	if fmt.Sprint(all[:5]) != "[2c 2d 2h 2s 3c]" {
		t.Errorf("deck starts with %v", all[:5])
	}
	if all[51].String() != "As" {
		t.Errorf("last card is %s, want As", all[51])
	}
	for i, c := range all {
		if c.Index() != i {
			t.Errorf("position %d holds %s with index %d", i, c, c.Index())
		}
	}
}

func TestNewDeckWithout(t *testing.T) {
	excluded := poker.NewCardSet(cards("As Kd 2c")...)
	d := poker.NewDeckWithout(excluded)
	if d.Len() != 49 {
		t.Fatalf("Len = %d, want 49", d.Len())
	}
	for _, c := range d.Cards() {
		if excluded.Contains(c) {
			t.Errorf("excluded card %s still in deck", c)
		}
	}
	if d.Cards()[0].String() != "2d" {
		t.Errorf("first card should be 2d (2c excluded), got %s", d.Cards()[0])
	}
}

func TestNewDeckWithoutEverything(t *testing.T) {
	all := poker.NewCardSet(poker.NewDeck().Cards()...)
	if d := poker.NewDeckWithout(all); d.Len() != 0 {
		t.Errorf("deck without all cards has %d cards", d.Len())
	}
}

func TestDeckCardsReturnsCopy(t *testing.T) {
	d := poker.NewDeck()
	cs := d.Cards()
	cs[0] = card("As") // Kopie verändern
	if d.Cards()[0].String() != "2c" {
		t.Error("changing the returned slice must not change the deck")
	}
}

func TestDeckRemove(t *testing.T) {
	d := poker.NewDeck()
	if !d.Remove(card("7h")) {
		t.Fatal("Remove should return true for a card in the deck")
	}
	if d.Len() != 51 {
		t.Errorf("Len = %d after Remove", d.Len())
	}
	if poker.NewCardSet(d.Cards()...).Contains(card("7h")) {
		t.Error("7h is still in the deck")
	}
	if d.Remove(card("7h")) {
		t.Error("removing the same card twice should return false")
	}
	if d.Len() != 51 {
		t.Error("failed Remove must not change the deck")
	}
}

func TestDeckRemoveKeepsOrder(t *testing.T) {
	d := poker.NewDeck()
	d.Remove(card("2d"))
	if fmt.Sprint(d.Cards()[:3]) != "[2c 2h 2s]" {
		t.Errorf("order broken after Remove: %v", d.Cards()[:3])
	}
}

func TestDeckShuffleKeepsAllCards(t *testing.T) {
	d := poker.NewDeck()
	d.Shuffle(newRNG(1))
	if d.Len() != 52 || poker.NewCardSet(d.Cards()...).Len() != 52 {
		t.Error("shuffle must keep all 52 different cards")
	}
}

func TestDeckShuffleChangesOrder(t *testing.T) {
	d := poker.NewDeck()
	d.Shuffle(newRNG(2))
	same := 0
	for i, c := range d.Cards() {
		if c.Index() == i {
			same++
		}
	}
	if same > 10 { // im Mittel bleibt nur ~1 Karte zufällig an ihrem Platz
		t.Errorf("%d of 52 cards did not move – deck looks unshuffled", same)
	}
}

func TestDeckShuffleIsReproducibleWithSeed(t *testing.T) {
	a, b := poker.NewDeck(), poker.NewDeck()
	a.Shuffle(newRNG(42))
	b.Shuffle(newRNG(42))
	if fmt.Sprint(a.Cards()) != fmt.Sprint(b.Cards()) {
		t.Error("same seed must give the same order")
	}
	c := poker.NewDeck()
	c.Shuffle(newRNG(43))
	if fmt.Sprint(a.Cards()) == fmt.Sprint(c.Cards()) {
		t.Error("different seeds should (almost always) give different orders")
	}
}

func TestDeckDraw(t *testing.T) {
	d := poker.NewDeck()
	drawn := d.Draw(3)
	if fmt.Sprint(drawn) != "[2c 2d 2h]" {
		t.Errorf("Draw(3) = %v", drawn)
	}
	if d.Len() != 49 {
		t.Errorf("Len = %d after drawing 3", d.Len())
	}
	if next := d.Draw(1); next[0].String() != "2s" {
		t.Errorf("next card should be 2s, got %v", next)
	}
}

func TestDeckDrawEdgeCases(t *testing.T) {
	d := poker.NewDeck()
	if got := d.Draw(0); len(got) != 0 || d.Len() != 52 {
		t.Error("Draw(0) should draw nothing")
	}
	if got := d.Draw(100); len(got) != 52 || d.Len() != 0 {
		t.Errorf("Draw(100) should return all 52 cards, got %d", len(got))
	}
	if got := d.Draw(1); len(got) != 0 {
		t.Error("drawing from an empty deck should return nothing")
	}
}

func TestDeckDrawnCardsAreNotInDeck(t *testing.T) {
	d := poker.NewDeck()
	d.Shuffle(newRNG(5))
	hand := d.Draw(7)
	rest := poker.NewCardSet(d.Cards()...)
	for _, c := range hand {
		if rest.Contains(c) {
			t.Errorf("drawn card %s is still in the deck", c)
		}
	}
	if len(hand)+d.Len() != 52 {
		t.Error("drawn + remaining must be 52")
	}
}
