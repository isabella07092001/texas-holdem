package poker

import (
	"fmt"
	"strings"
)

// Zeilen- und Spaltennummern der Summen im 2D-Array (Folie 10).
const (
	SumRow = NumSuits // Zeile 4: Spaltensummen = Anzahl Karten je Rang
	SumCol = NumRanks // Spalte 13: Zeilensummen = Anzahl Karten je Farbe
)

// CardsCalculator ist das zweidimensionale Array ganzer Zahlen aus den Folien 8–11
// ("quasi als Tabelle"). Pro Zelle steht die Anzahl der Karten der Hand:
//
//	          2  3  4  5  6  7  8  9 10  J  Q  K  A │ Σ
//	C  [0]                                          │ [0][13]
//	D  [1]                                          │ [1][13]
//	H  [2]                                          │ [2][13]
//	S  [3]                                          │ [3][13]
//	Σ  [4]  [4][0] …                       [4][12]  │ [4][13]
//
// Zeile = Farbe (Suit), Spalte = Rang − 2. Zeile 4 enthält die Spaltensummen,
// Spalte 13 die Zeilensummen. Die Zelle [4][13], die auf den Folien leer ist,
// enthält hier die Gesamtzahl der Karten.
type CardsCalculator [NumSuits + 1][NumRanks + 1]int

// NewCardsCalculator füllt die Tabelle mit den gegebenen Karten.
func NewCardsCalculator(cards ...Card) CardsCalculator {
	var c CardsCalculator
	for _, card := range cards {
		c.Add(card)
	}
	return c
}

// Add trägt eine Karte ein und hält die Summen aktuell.
func (c *CardsCalculator) Add(card Card) {
	row, col := int(card.suit), card.rank.column()
	c[row][col]++
	c[row][SumCol]++
	c[SumRow][col]++
	c[SumRow][SumCol]++
}

// Count liefert den Eintrag für eine bestimmte Karte (0 oder 1).
func (c *CardsCalculator) Count(s Suit, r Rank) int { return c[s][r.column()] }

// RankSum liefert die Spaltensumme: wie oft der Rang vorkommt ([4][col]).
func (c *CardsCalculator) RankSum(r Rank) int { return c[SumRow][r.column()] }

// SuitSum liefert die Zeilensumme: wie viele Karten die Farbe hat ([row][13]).
func (c *CardsCalculator) SuitSum(s Suit) int { return c[s][SumCol] }

// Total liefert die Anzahl aller eingetragenen Karten ([4][13]).
func (c *CardsCalculator) Total() int { return c[SumRow][SumCol] }

// Rows liefert die Tabelle als verschachtelte Liste (z. B. für JSON).
func (c *CardsCalculator) Rows() [][]int {
	rows := make([][]int, len(c))
	for i := range c {
		rows[i] = append([]int(nil), c[i][:]...)
	}
	return rows
}

// String liefert die Tabelle in der Darstellung der Folien.
func (c CardsCalculator) String() string {
	var b strings.Builder
	b.WriteString("  ")
	for col := 0; col < NumRanks; col++ {
		label := rankOfColumn(col).String()
		if label == "T" {
			label = "10"
		}
		fmt.Fprintf(&b, "%3s", label)
	}
	b.WriteString(" |  Σ\n")
	labels := [NumSuits + 1]string{"C", "D", "H", "S", "Σ"}
	for row := range c {
		if row == SumRow {
			b.WriteString("  " + strings.Repeat("-", 3*NumRanks) + " +---\n")
		}
		fmt.Fprintf(&b, "%s ", labels[row])
		for col := 0; col < NumRanks; col++ {
			fmt.Fprintf(&b, "%3d", c[row][col])
		}
		fmt.Fprintf(&b, " |%3d\n", c[row][SumCol])
	}
	return b.String()
}
