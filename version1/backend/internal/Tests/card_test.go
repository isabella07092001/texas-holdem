package tests

import (
	"encoding/json"
	"fmt"
	"testing"

	"texasholdem/internal/poker"
)

// ---------- Suit ----------

func TestSuitString(t *testing.T) {
	tests := []struct {
		suit   poker.Suit
		short  string
		symbol string
	}{
		{poker.Clubs, "c", "♣"},
		{poker.Diamonds, "d", "♦"},
		{poker.Hearts, "h", "♥"},
		{poker.Spades, "s", "♠"},
	}
	for _, tt := range tests {
		if got := tt.suit.String(); got != tt.short {
			t.Errorf("Suit(%d).String() = %q, want %q", tt.suit, got, tt.short)
		}
		if got := tt.suit.Symbol(); got != tt.symbol {
			t.Errorf("Suit(%d).Symbol() = %q, want %q", tt.suit, got, tt.symbol)
		}
	}
}

func TestSuitInvalidValues(t *testing.T) {
	for _, s := range []poker.Suit{4, 7, 255} {
		if s.String() != "?" || s.Symbol() != "?" {
			t.Errorf("Suit(%d) should print as ?", s)
		}
	}
}

func TestSuitConstants(t *testing.T) {
	if poker.Clubs != 0 || poker.Diamonds != 1 || poker.Hearts != 2 || poker.Spades != 3 {
		t.Error("suit constants must be 0..3 in the order c, d, h, s")
	}
	if poker.NumSuits != 4 {
		t.Errorf("NumSuits = %d", poker.NumSuits)
	}
}

// ---------- Rank ----------

func TestRankStringAndValues(t *testing.T) {
	want := []struct {
		rank  poker.Rank
		value int
		short string
	}{
		{poker.Two, 2, "2"}, {poker.Three, 3, "3"}, {poker.Four, 4, "4"}, {poker.Five, 5, "5"},
		{poker.Six, 6, "6"}, {poker.Seven, 7, "7"}, {poker.Eight, 8, "8"}, {poker.Nine, 9, "9"},
		{poker.Ten, 10, "T"}, {poker.Jack, 11, "J"}, {poker.Queen, 12, "Q"}, {poker.King, 13, "K"},
		{poker.Ace, 14, "A"},
	}
	if len(want) != poker.NumRanks {
		t.Fatalf("expected %d ranks", poker.NumRanks)
	}
	for _, tt := range want {
		if int(tt.rank) != tt.value {
			t.Errorf("%s has value %d, want %d", tt.short, tt.rank, tt.value)
		}
		if !tt.rank.Valid() {
			t.Errorf("%s should be valid", tt.short)
		}
		if got := tt.rank.String(); got != tt.short {
			t.Errorf("Rank(%d).String() = %q, want %q", tt.rank, got, tt.short)
		}
	}
}

func TestRankInvalidValues(t *testing.T) {
	for _, r := range []poker.Rank{0, 1, 15, 200} {
		if r.Valid() {
			t.Errorf("Rank(%d) should be invalid", r)
		}
		if r.String() != "?" {
			t.Errorf("Rank(%d).String() = %q, want ?", r, r.String())
		}
	}
}

// ---------- NewCard ----------

func TestNewCardValid(t *testing.T) {
	c, err := poker.NewCard(poker.Ace, poker.Spades)
	if err != nil {
		t.Fatal(err)
	}
	if c.Rank() != poker.Ace || c.Suit() != poker.Spades || c.String() != "As" {
		t.Errorf("unexpected card %v", c)
	}
	if !c.IsValid() {
		t.Error("card should be valid")
	}
}

func TestNewCardInvalid(t *testing.T) {
	if _, err := poker.NewCard(1, poker.Spades); err == nil {
		t.Error("rank 1 should be rejected")
	}
	if _, err := poker.NewCard(15, poker.Spades); err == nil {
		t.Error("rank 15 should be rejected")
	}
	if _, err := poker.NewCard(poker.Ace, 4); err == nil {
		t.Error("suit 4 should be rejected")
	}
}

func TestZeroCardIsInvalid(t *testing.T) {
	var c poker.Card
	if c.IsValid() {
		t.Error("the zero value Card{} must not be a valid card")
	}
}

// ---------- ParseCard ----------

func TestParseCardValid(t *testing.T) {
	tests := map[string]string{
		"As":     "As",
		"as":     "As", // Kleinbuchstaben
		"AS":     "As", // Großbuchstaben
		"aS":     "As",
		"Td":     "Td",
		"td":     "Td",
		"10h":    "Th", // Zehn als "10"
		"10H":    "Th",
		" Kc ":   "Kc", // Leerzeichen
		"\t2s\n": "2s",
		"9c":     "9c",
		"Jd":     "Jd",
		"Qh":     "Qh",
	}
	for in, want := range tests {
		c, err := poker.ParseCard(in)
		if err != nil {
			t.Errorf("ParseCard(%q): unexpected error %v", in, err)
			continue
		}
		if c.String() != want {
			t.Errorf("ParseCard(%q) = %s, want %s", in, c, want)
		}
	}
}

func TestParseCardInvalid(t *testing.T) {
	for _, in := range []string{
		"",    // leer
		" ",   // nur Leerzeichen
		"A",   // zu kurz
		"Asd", // zu lang
		"1s",  // Rang 1 gibt es nicht
		"0s",  // Rang 0 gibt es nicht
		"11h", // nur "10" wird als Zehn erkannt
		"Ax",  // unbekannte Farbe
		"Zs",  // unbekannter Rang
		"sA",  // vertauscht
		"10",  // Zehn ohne Farbe
		"A♠",  // Symbol statt Buchstabe
		"A s", // Leerzeichen in der Mitte
	} {
		if c, err := poker.ParseCard(in); err == nil {
			t.Errorf("ParseCard(%q) = %s, expected error", in, c)
		}
	}
}

func TestParseCardRoundTripForAllCards(t *testing.T) {
	for _, c := range poker.NewDeck().Cards() {
		parsed, err := poker.ParseCard(c.String())
		if err != nil {
			t.Fatalf("ParseCard(%q): %v", c, err)
		}
		if parsed != c {
			t.Errorf("round trip %s → %s", c, parsed)
		}
	}
}

func TestParseCards(t *testing.T) {
	got, err := poker.ParseCards([]string{"As", "10d", "2c"})
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(got) != "[As Td 2c]" {
		t.Errorf("ParseCards = %v", got)
	}

	empty, err := poker.ParseCards(nil)
	if err != nil || len(empty) != 0 {
		t.Errorf("ParseCards(nil) = %v, %v", empty, err)
	}

	if _, err := poker.ParseCards([]string{"As", "Xx", "2c"}); err == nil {
		t.Error("ParseCards should fail on an invalid card")
	}
}

func TestMustParseCard(t *testing.T) {
	if card("Kh").String() != "Kh" {
		t.Error("MustParseCard failed for a valid card")
	}
	expectPanic(t, "MustParseCard(\"Xx\")", func() { poker.MustParseCard("Xx") })
}

func TestMustParseCards(t *testing.T) {
	got := cards("As  Kd\t7c") // mehrere Leerzeichen und Tab
	if len(got) != 3 || fmt.Sprint(got) != "[As Kd 7c]" {
		t.Errorf("MustParseCards = %v", got)
	}
	if len(cards("")) != 0 {
		t.Error("empty string should give no cards")
	}
	expectPanic(t, "MustParseCards with invalid card", func() { poker.MustParseCards("As Xx") })
}

// ---------- Getter, Index, String ----------

func TestCardAccessors(t *testing.T) {
	c := card("Qd")
	if c.Rank() != poker.Queen {
		t.Errorf("Rank() = %v", c.Rank())
	}
	if c.Suit() != poker.Diamonds {
		t.Errorf("Suit() = %v", c.Suit())
	}
	if fmt.Sprint(c) != "Qd" {
		t.Errorf("fmt uses String(): got %q", fmt.Sprint(c))
	}
}

func TestCardIndexKnownValues(t *testing.T) {
	tests := map[string]int{"2c": 0, "2d": 1, "2h": 2, "2s": 3, "3c": 4, "3h": 6, "Ac": 48, "As": 51}
	for s, want := range tests {
		if got := card(s).Index(); got != want {
			t.Errorf("%s.Index() = %d, want %d", s, got, want)
		}
	}
}

func TestCardIndexIsUniqueAndInRange(t *testing.T) {
	seen := make(map[int]poker.Card)
	for r := poker.Two; r <= poker.Ace; r++ {
		for s := poker.Clubs; s <= poker.Spades; s++ {
			c, err := poker.NewCard(r, s)
			if err != nil {
				t.Fatal(err)
			}
			i := c.Index()
			if i < 0 || i >= poker.DeckSize {
				t.Fatalf("%s has index %d outside 0..51", c, i)
			}
			if other, dup := seen[i]; dup {
				t.Fatalf("%s and %s share index %d", c, other, i)
			}
			seen[i] = c
		}
	}
	if len(seen) != poker.DeckSize {
		t.Errorf("expected %d different indices, got %d", poker.DeckSize, len(seen))
	}
}

func TestCardsAreComparable(t *testing.T) {
	if card("As") != card("as") {
		t.Error("equal cards must compare equal with ==")
	}
	if card("As") == card("Ah") {
		t.Error("different cards must not be equal")
	}
}

// ---------- JSON ----------

func TestCardMarshalJSON(t *testing.T) {
	data, err := json.Marshal(cards("As Td 2c"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `["As","Td","2c"]` {
		t.Errorf("json = %s", data)
	}
}

func TestCardMarshalJSONInsideStruct(t *testing.T) {
	v := struct {
		Hole []poker.Card `json:"hole"`
	}{Hole: cards("Kh Kd")}
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"hole":["Kh","Kd"]}` {
		t.Errorf("json = %s", data)
	}
}

func TestCardUnmarshalJSON(t *testing.T) {
	var got []poker.Card
	if err := json.Unmarshal([]byte(`["As","10d","kc"]`), &got); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(got) != "[As Td Kc]" {
		t.Errorf("unmarshal = %v", got)
	}
}

func TestCardUnmarshalJSONErrors(t *testing.T) {
	// ungültige Karte, Zahl, Objekt, Liste statt einzelner Karte, leerer Text
	for _, in := range []string{`"Xx"`, `42`, `{}`, `["As"]`, `""`} {
		var c poker.Card
		if err := json.Unmarshal([]byte(in), &c); err == nil {
			t.Errorf("unmarshal %s should fail, got %v", in, c)
		}
	}
}

func TestCardJSONRoundTripForAllCards(t *testing.T) {
	all := poker.NewDeck().Cards()
	data, err := json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	var back []poker.Card
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if len(back) != len(all) {
		t.Fatalf("got %d cards back", len(back))
	}
	for i := range all {
		if all[i] != back[i] {
			t.Errorf("card %d: %s → %s", i, all[i], back[i])
		}
	}
}
