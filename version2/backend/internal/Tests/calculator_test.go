package tests

import (
	"strings"
	"testing"

	"texasholdem/internal/poker"
)

// Tests für das zweidimensionale Array cardsCalculator (Folien 8–19).
// Zeile = Farbe (C, D, H, S, Σ), Spalte = Rang (2 … A, Σ).

func TestCalculatorConstants(t *testing.T) {
	if poker.SumRow != 4 || poker.SumCol != 13 {
		t.Errorf("SumRow = %d, SumCol = %d; slides use [4][…] and […][13]", poker.SumRow, poker.SumCol)
	}
	var c poker.CardsCalculator
	if len(c) != 5 || len(c[0]) != 14 {
		t.Errorf("array has size %d × %d, want 5 × 14", len(c), len(c[0]))
	}
}

func TestCalculatorEmpty(t *testing.T) {
	c := poker.NewCardsCalculator()
	for row := range c {
		for col := range c[row] {
			if c[row][col] != 0 {
				t.Fatalf("cell [%d][%d] = %d, want 0", row, col, c[row][col])
			}
		}
	}
}

// Folie 9: 6♠ 6♣ 10♣ 10♦ K♦ – pro Zelle die Anzahl der Karten.
func TestCalculatorSlide9TwoPairs(t *testing.T) {
	got := poker.NewCardsCalculator(cards("6s 6c Tc Td Kd")...)
	want := poker.CardsCalculator{
		//2  3  4  5  6  7  8  9 10  J  Q  K  A  Σ
		{0, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 0, 2}, // C
		{0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 1, 0, 2}, // D
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, // H
		{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1}, // S
		{0, 0, 0, 0, 2, 0, 0, 0, 2, 0, 0, 1, 0, 5}, // Σ (Folie 12: zwei Paare)
	}
	if got != want {
		t.Errorf("table differs from slide 9/12:\n%v\nwant:\n%v", got, want)
	}
}

// Folie 11: K♣ K♥ K♠ 10♣ 10♠ – Full House mit Zeilen- und Spaltensummen.
func TestCalculatorSlide11FullHouse(t *testing.T) {
	got := poker.NewCardsCalculator(cards("Kc Kh Ks Tc Ts")...)
	want := poker.CardsCalculator{
		{0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 1, 0, 2},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1},
		{0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 1, 0, 2},
		{0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 3, 0, 5},
	}
	if got != want {
		t.Errorf("table differs from slide 11:\n%v\nwant:\n%v", got, want)
	}
}

// Folie 13: Poker – Spaltensumme 4 bei der 8.
func TestCalculatorSlide13Poker(t *testing.T) {
	c := poker.NewCardsCalculator(cards("8c 8d 8h 8s Qc")...)
	if c.RankSum(poker.Eight) != 4 || c.RankSum(poker.Queen) != 1 {
		t.Errorf("column sums: 8 → %d, Q → %d", c.RankSum(poker.Eight), c.RankSum(poker.Queen))
	}
	for s, want := range []int{2, 1, 1, 1} {
		if got := c.SuitSum(poker.Suit(s)); got != want {
			t.Errorf("row sum %s = %d, want %d", poker.Suit(s).Name(), got, want)
		}
	}
}

// Folie 15: Flush – Zeilensumme 5 bei Kreuz.
func TestCalculatorSlide15Flush(t *testing.T) {
	c := poker.NewCardsCalculator(cards("Qc 8c 6c 4c 3c")...)
	if c.SuitSum(poker.Club) != 5 {
		t.Errorf("row sum C = %d, want 5", c.SuitSum(poker.Club))
	}
	for _, r := range []poker.Rank{poker.Three, poker.Four, poker.Six, poker.Eight, poker.Queen} {
		if c.Count(poker.Club, r) != 1 || c.RankSum(r) != 1 {
			t.Errorf("rank %s should appear once in C", r)
		}
	}
}

// Folie 17: Straße 2–6 – fünf Spaltensummen 1 nebeneinander.
func TestCalculatorSlide17Straight(t *testing.T) {
	c := poker.NewCardsCalculator(cards("2d 3c 4s 5d 6c")...)
	for r := poker.Two; r <= poker.Six; r++ {
		if c.RankSum(r) != 1 {
			t.Errorf("column sum %s = %d, want 1", r, c.RankSum(r))
		}
	}
	if c.SuitSum(poker.Club) != 2 || c.SuitSum(poker.Diamond) != 2 || c.SuitSum(poker.Heart) != 0 || c.SuitSum(poker.Spade) != 1 {
		t.Error("row sums differ from slide 17 (2, 2, 0, 1)")
	}
}

// Folie 19: Straight Flush 5–9 in Kreuz. (Die Folie zeigt bei S fälschlich
// eine Zeilensumme 5; richtig ist 0, alle Karten sind Kreuz.)
func TestCalculatorSlide19StraightFlush(t *testing.T) {
	c := poker.NewCardsCalculator(cards("5c 6c 7c 8c 9c")...)
	if c.SuitSum(poker.Club) != 5 || c.SuitSum(poker.Spade) != 0 {
		t.Errorf("row sums C = %d, S = %d", c.SuitSum(poker.Club), c.SuitSum(poker.Spade))
	}
}

func TestCalculatorSumsAreConsistent(t *testing.T) {
	// Für beliebige Hände: Zeilensummen, Spaltensummen und Gesamtzahl passen zusammen.
	rng := newRNG(3)
	for n := 0; n <= 7; n++ {
		for i := 0; i < 200; i++ {
			cs := randomCards(rng, n)
			c := poker.NewCardsCalculator(cs...)
			if c.Total() != n || c[poker.SumRow][poker.SumCol] != n {
				t.Fatalf("total %d for %d cards", c.Total(), n)
			}
			for row := 0; row < poker.NumSuits; row++ {
				sum := 0
				for col := 0; col < poker.NumRanks; col++ {
					sum += c[row][col]
				}
				if sum != c[row][poker.SumCol] {
					t.Fatalf("row %d: cells sum to %d, Σ says %d", row, sum, c[row][poker.SumCol])
				}
			}
			for col := 0; col < poker.NumRanks; col++ {
				sum := 0
				for row := 0; row < poker.NumSuits; row++ {
					sum += c[row][col]
				}
				if sum != c[poker.SumRow][col] {
					t.Fatalf("column %d: cells sum to %d, Σ says %d", col, sum, c[poker.SumRow][col])
				}
			}
		}
	}
}

func TestCalculatorCellPositions(t *testing.T) {
	// Folie 10: Zelle [Farbe][Rang − 2]
	tests := []struct {
		card     string
		row, col int
	}{
		{"2c", 0, 0}, {"Ac", 0, 12}, {"2s", 3, 0}, {"As", 3, 12}, {"Td", 1, 8}, {"Jh", 2, 9},
	}
	for _, tt := range tests {
		c := poker.NewCardsCalculator(card(tt.card))
		if c[tt.row][tt.col] != 1 {
			t.Errorf("%s should be in cell [%d][%d]", tt.card, tt.row, tt.col)
		}
	}
}

func TestCalculatorAdd(t *testing.T) {
	var c poker.CardsCalculator
	c.Add(card("Kh"))
	c.Add(card("Ks"))
	if c.Count(poker.Heart, poker.King) != 1 || c.RankSum(poker.King) != 2 || c.SuitSum(poker.Heart) != 1 || c.Total() != 2 {
		t.Errorf("Add did not update the sums:\n%v", c)
	}
}

func TestCalculatorRows(t *testing.T) {
	c := poker.NewCardsCalculator(cards("Kc Kh Ks Tc Ts")...)
	rows := c.Rows()
	if len(rows) != 5 || len(rows[0]) != 14 || rows[4][11] != 3 {
		t.Fatalf("Rows() = %v", rows)
	}
	rows[4][11] = 99
	if c.RankSum(poker.King) != 3 {
		t.Error("Rows must return a copy")
	}
}

func TestCalculatorString(t *testing.T) {
	s := poker.NewCardsCalculator(cards("Kc Kh Ks Tc Ts")...).String()
	for _, want := range []string{"10", "Σ", "C ", "S "} {
		if !strings.Contains(s, want) {
			t.Errorf("String() misses %q:\n%s", want, s)
		}
	}
	if lines := strings.Split(strings.TrimRight(s, "\n"), "\n"); len(lines) != 7 {
		t.Errorf("expected header + 4 suit rows + separator + Σ row, got %d lines:\n%s", len(lines), s)
	}
}
