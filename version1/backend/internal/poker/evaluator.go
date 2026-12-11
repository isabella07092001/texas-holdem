package poker

import (
	"fmt"
	"math/bits"
)

// HandEvaluator bewertet eine Menge von 5 bis 7 Karten und liefert den Wert
// der besten daraus bildbaren 5-Karten-Hand.
type HandEvaluator interface {
	Evaluate(cards []Card) HandValue
}

// Evaluator ist die Standardimplementierung von HandEvaluator. Er arbeitet mit
// Bitmasken (ein Bit je Rang) und kommt ohne Speicherallokation aus, sodass er
// in Simulationen millionenfach aufgerufen werden kann.
type Evaluator struct{}

// NewEvaluator erzeugt einen Evaluator.
func NewEvaluator() *Evaluator { return &Evaluator{} }

// Evaluate liefert den Wert der besten 5-Karten-Hand aus 5 bis 7 Karten.
func (e *Evaluator) Evaluate(cards []Card) HandValue {
	var counts [Ace + 1]uint8
	var suitMasks [NumSuits]uint16
	var rankMask uint16

	for _, c := range cards {
		counts[c.rank]++
		suitMasks[c.suit] |= 1 << c.rank
		rankMask |= 1 << c.rank
	}

	// Flush / Straight Flush. Bei höchstens 7 Karten schließt ein Flush
	// Vierling und Full House aus, daher kann hier direkt zurückgegeben werden.
	for _, m := range suitMasks {
		if bits.OnesCount16(m) >= 5 {
			if high := straightHigh(m); high != 0 {
				return newHandValue(StraightFlush, high)
			}
			r := topRanks(m, 5)
			return newHandValue(Flush, r[:]...)
		}
	}

	// Gruppen (Vierling, Drillinge, Paare) absteigend nach Rang sammeln.
	var quad, trip1, trip2, pair1, pair2 Rank
	for r := Ace; r >= Two; r-- {
		switch counts[r] {
		case 4:
			quad = r
		case 3:
			if trip1 == 0 {
				trip1 = r
			} else if trip2 == 0 {
				trip2 = r
			}
		case 2:
			if pair1 == 0 {
				pair1 = r
			} else if pair2 == 0 {
				pair2 = r
			}
		}
	}

	switch {
	case quad != 0:
		k := topRanks(rankMask&^bit(quad), 1)
		return newHandValue(FourOfAKind, quad, k[0])
	case trip1 != 0 && (trip2 != 0 || pair1 != 0):
		return newHandValue(FullHouse, trip1, max(trip2, pair1))
	}

	if high := straightHigh(rankMask); high != 0 {
		return newHandValue(Straight, high)
	}

	switch {
	case trip1 != 0:
		k := topRanks(rankMask&^bit(trip1), 2)
		return newHandValue(ThreeOfAKind, trip1, k[0], k[1])
	case pair2 != 0:
		k := topRanks(rankMask&^bit(pair1)&^bit(pair2), 1)
		return newHandValue(TwoPair, pair1, pair2, k[0])
	case pair1 != 0:
		k := topRanks(rankMask&^bit(pair1), 3)
		return newHandValue(OnePair, pair1, k[0], k[1], k[2])
	}
	r := topRanks(rankMask, 5)
	return newHandValue(HighCard, r[:]...)
}

// BestHand bestimmt die beste 5-Karten-Kombination aus 5 bis 7 Karten.
// Langsamer als Evaluate (probiert alle Kombinationen), daher für Anzeigezwecke gedacht.
func (e *Evaluator) BestHand(cards []Card) ([]Card, HandValue, error) {
	if len(cards) < 5 || len(cards) > 7 {
		return nil, 0, fmt.Errorf("need 5 to 7 cards, got %d", len(cards))
	}
	if NewCardSet(cards...).Len() != len(cards) {
		return nil, 0, fmt.Errorf("cards contain duplicates")
	}
	var best []Card
	var bestValue HandValue
	combo := make([]Card, 5)
	forEachCombination(len(cards), 5, func(idx []int) {
		for i, j := range idx {
			combo[i] = cards[j]
		}
		if v := e.Evaluate(combo); best == nil || v > bestValue {
			bestValue = v
			best = append(best[:0], combo...)
		}
	})
	return best, bestValue, nil
}

// forEachCombination ruft fn für jede k-Kombination der Indizes 0..n-1 auf.
func forEachCombination(n, k int, fn func(idx []int)) {
	idx := make([]int, k)
	var rec func(pos, start int)
	rec = func(pos, start int) {
		if pos == k {
			fn(idx)
			return
		}
		for i := start; i <= n-(k-pos); i++ {
			idx[pos] = i
			rec(pos+1, i+1)
		}
	}
	rec(0, 0)
}

func bit(r Rank) uint16 { return 1 << r }

// straightHigh liefert die höchste Karte einer Straße in der Rangmaske oder 0.
// Das Ass zählt auch als Eins (Wheel A-2-3-4-5).
func straightHigh(mask uint16) Rank {
	if mask&bit(Ace) != 0 {
		mask |= 1 << 1
	}
	for high := Ace; high >= Five; high-- {
		need := uint16(0x1F) << (high - 4)
		if mask&need == need {
			return high
		}
	}
	return 0
}

// topRanks liefert die n höchsten Ränge der Maske (n ≤ 5).
func topRanks(mask uint16, n int) [5]Rank {
	var out [5]Rank
	i := 0
	for r := Ace; r >= Two && i < n; r-- {
		if mask&bit(r) != 0 {
			out[i] = r
			i++
		}
	}
	return out
}
