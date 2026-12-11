package tests

import (
	"encoding/json"
	"fmt"
	"testing"

	"texasholdem/internal/poker"
)

// ---------- Suit ----------

func TestSuitOrderMatchesSlideRows(t *testing.T) {
	// Folie 8: Zeilen C, D, H, S → 0, 1, 2, 3
	if poker.Club != 0 || poker.Diamond != 1 || poker.Heart != 2 || poker.Spade != 3 {
		t.Error("suits must be 0..3 in the order CLUB, DIAMOND, HEART, SPADE")
	}
	if poker.NumSuits != 4 {
		t.Errorf("NumSuits = %d", poker.NumSuits)
	}
}

func TestSuitTexts(t *testing.T) {
	tests := []struct {
		suit                poker.Suit
		short, symbol, name string
	}{
		{poker.Club, "c", "♣", "CLUB"},
		{poker.Diamond, "d", "♦", "DIAMOND"},
		{poker.Heart, "h", "♥", "HEART"},
		{poker.Spade, "s", "♠", "SPADE"},
	}
	for _, tt := range tests {
		if tt.suit.String() != tt.short || tt.suit.Symbol() != tt.symbol || tt.suit.Name() != tt.name {
			t.Errorf("Suit(%d): got %q %q %q", tt.suit, tt.suit.String(), tt.suit.Symbol(), tt.suit.Name())
		}
	}
}

func TestSuitInvalidValues(t *testing.T) {
	for _, s := range []poker.Suit{4, 9, 255} {
		if s.String() != "?" || s.Symbol() != "?" || s.Name() != "?" {
			t.Errorf("Suit(%d) should print as ?", s)
		}
	}
}

// ---------- Rank ----------

func TestRankNorvigCoding(t *testing.T) {
	// Folie 2: 2–10 für die Werte, Jack 11, Queen 12, King 13, Ace 14
	want := []struct {
		rank        poker.Rank
		value       int
		short, name string
	}{
		{poker.Two, 2, "2", "TWO"}, {poker.Three, 3, "3", "THREE"}, {poker.Four, 4, "4", "FOUR"},
		{poker.Five, 5, "5", "FIVE"}, {poker.Six, 6, "6", "SIX"}, {poker.Seven, 7, "7", "SEVEN"},
		{poker.Eight, 8, "8", "EIGHT"}, {poker.Nine, 9, "9", "NINE"}, {poker.Ten, 10, "T", "TEN"},
		{poker.Jack, 11, "J", "JACK"}, {poker.Queen, 12, "Q", "QUEEN"}, {poker.King, 13, "K", "KING"},
		{poker.Ace, 14, "A", "ACE"},
	}
	if len(want) != poker.NumRanks {
		t.Fatalf("expected %d ranks", poker.NumRanks)
	}
	for _, tt := range want {
		if int(tt.rank) != tt.value || !tt.rank.Valid() || tt.rank.String() != tt.short || tt.rank.Name() != tt.name {
			t.Errorf("%s: value %d valid %v string %q name %q", tt.name, tt.rank, tt.rank.Valid(), tt.rank.String(), tt.rank.Name())
		}
	}
}

func TestRankInvalidValues(t *testing.T) {
	for _, r := range []poker.Rank{0, 1, 15, 200} {
		if r.Valid() || r.String() != "?" || r.Name() != "?" {
			t.Errorf("Rank(%d) should be invalid", r)
		}
	}
}

// ---------- Card ----------

func TestNewCardLikeSlideConstructor(t *testing.T) {
	// Folie 7: Card(Suit s, Rank r)
	c, err := poker.NewCard(poker.Spade, poker.Six)
	if err != nil {
		t.Fatal(err)
	}
	if c.Suit() != poker.Spade || c.Rank() != poker.Six || c.String() != "6s" || !c.IsValid() {
		t.Errorf("unexpected card %v", c)
	}
}

func TestNewCardInvalid(t *testing.T) {
	if _, err := poker.NewCard(4, poker.Ace); err == nil {
		t.Error("suit 4 should be rejected")
	}
	if _, err := poker.NewCard(poker.Spade, 1); err == nil {
		t.Error("rank 1 should be rejected")
	}
	if _, err := poker.NewCard(poker.Spade, 15); err == nil {
		t.Error("rank 15 should be rejected")
	}
}

func TestZeroCardIsInvalid(t *testing.T) {
	var c poker.Card
	if c.IsValid() {
		t.Error("Card{} must not be valid")
	}
}

func TestCardDisplay(t *testing.T) {
	tests := map[string]string{"As": "A♠", "Td": "10♦", "6c": "6♣", "Kh": "K♥"}
	for in, want := range tests {
		if got := card(in).Display(); got != want {
			t.Errorf("%s.Display() = %q, want %q", in, got, want)
		}
	}
}

func TestParseCardValid(t *testing.T) {
	tests := map[string]string{
		"As": "As", "as": "As", "AS": "As", "Td": "Td", "td": "Td",
		"10h": "Th", "10H": "Th", " Kc ": "Kc", "\t2s\n": "2s", "9c": "9c", "Jd": "Jd", "Qh": "Qh",
	}
	for in, want := range tests {
		c, err := poker.ParseCard(in)
		if err != nil || c.String() != want {
			t.Errorf("ParseCard(%q) = %v, %v; want %s", in, c, err, want)
		}
	}
}

func TestParseCardInvalid(t *testing.T) {
	for _, in := range []string{"", " ", "A", "Asd", "1s", "0s", "11h", "Ax", "Zs", "sA", "10", "A♠", "A s"} {
		if c, err := poker.ParseCard(in); err == nil {
			t.Errorf("ParseCard(%q) = %s, expected error", in, c)
		}
	}
}

func TestParseCardRoundTripForAllCards(t *testing.T) {
	for _, c := range poker.NewDeck().Cards() {
		if p, err := poker.ParseCard(c.String()); err != nil || p != c {
			t.Errorf("round trip %s → %v (%v)", c, p, err)
		}
	}
}

func TestParseCards(t *testing.T) {
	got, err := poker.ParseCards([]string{"As", "10d", "2c"})
	if err != nil || fmt.Sprint(got) != "[As Td 2c]" {
		t.Errorf("ParseCards = %v, %v", got, err)
	}
	if _, err := poker.ParseCards([]string{"As", "Xx"}); err == nil {
		t.Error("expected error for invalid card")
	}
	if got, err := poker.ParseCards(nil); err != nil || len(got) != 0 {
		t.Error("ParseCards(nil) should return no cards")
	}
}

func TestMustParse(t *testing.T) {
	if fmt.Sprint(cards("As  Kd\t7c")) != "[As Kd 7c]" {
		t.Error("MustParseCards failed")
	}
	expectPanic(t, "MustParseCard", func() { poker.MustParseCard("Xx") })
	expectPanic(t, "MustParseCards", func() { poker.MustParseCards("As Xx") })
}

func TestCardIndex(t *testing.T) {
	tests := map[string]int{"2c": 0, "2d": 1, "2h": 2, "2s": 3, "3c": 4, "Ac": 48, "As": 51}
	for s, want := range tests {
		if got := card(s).Index(); got != want {
			t.Errorf("%s.Index() = %d, want %d", s, got, want)
		}
	}
	seen := map[int]bool{}
	for _, c := range poker.NewDeck().Cards() {
		if c.Index() < 0 || c.Index() > 51 || seen[c.Index()] {
			t.Fatalf("bad or duplicate index %d for %s", c.Index(), c)
		}
		seen[c.Index()] = true
	}
}

func TestCardJSON(t *testing.T) {
	data, err := json.Marshal(cards("As Td 2c"))
	if err != nil || string(data) != `["As","Td","2c"]` {
		t.Fatalf("marshal = %s, %v", data, err)
	}
	var back []poker.Card
	if err := json.Unmarshal([]byte(`["As","10d","kc"]`), &back); err != nil || fmt.Sprint(back) != "[As Td Kc]" {
		t.Errorf("unmarshal = %v, %v", back, err)
	}
	for _, bad := range []string{`"Xx"`, `42`, `{}`, `["As"]`, `""`} {
		var c poker.Card
		if err := json.Unmarshal([]byte(bad), &c); err == nil {
			t.Errorf("unmarshal %s should fail", bad)
		}
	}
}
