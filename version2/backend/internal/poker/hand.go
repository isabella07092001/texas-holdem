package poker

import (
	"bytes"
	"fmt"
	"strings"
)

// Grenzen für die Größe einer Hand: 5 Karten (eine Pokerhand) bis
// 7 Karten (2 Hole Cards + 5 Boardkarten bei Texas Hold'em).
const (
	MinHandSize = 5
	MaxHandSize = 7
)

// Hand ist eine Hand mit 5 bis 7 Karten (Folien 6–7).
//
// Wie auf den Folien besitzt die Hand die Instanzvariable handVal, die mit
// NotValid ("ungültig") initialisiert und erst in HandVal() – dem getHandVal()
// der Folien – berechnet wird. Grundlage der Bewertung ist das 2D-Array
// cardsCalculator (Folien 8–11).
type Hand struct {
	cards           [MaxHandSize]Card
	size            int
	handVal         HandVal   // NotValid, bis die Hand bewertet wurde
	value           HandValue // Norvig-Tupel, gültig sobald handVal != NotValid
	cardsCalculator CardsCalculator
}

// NewHand erzeugt eine Hand aus 5 bis 7 verschiedenen Karten.
func NewHand(cards ...Card) (*Hand, error) {
	if len(cards) < MinHandSize || len(cards) > MaxHandSize {
		return nil, fmt.Errorf("a hand needs %d to %d cards, got %d", MinHandSize, MaxHandSize, len(cards))
	}
	for _, c := range cards {
		if !c.IsValid() {
			return nil, fmt.Errorf("invalid card in hand")
		}
	}
	if NewCardSet(cards...).Len() != len(cards) {
		return nil, fmt.Errorf("hand contains duplicate cards")
	}
	h := &Hand{}
	h.init(cards)
	return h, nil
}

// init füllt die Hand ohne Prüfung (für geprüfte Eingaben im Evaluator).
func (h *Hand) init(cards []Card) {
	h.size = copy(h.cards[:], cards)
	h.handVal = NotValid
	h.cardsCalculator = CardsCalculator{}
	for _, c := range h.cards[:h.size] {
		h.cardsCalculator.Add(c)
	}
}

// Cards liefert eine Kopie der Karten.
func (h *Hand) Cards() []Card { return append([]Card(nil), h.cards[:h.size]...) }

// Size liefert die Anzahl der Karten.
func (h *Hand) Size() int { return h.size }

// CardsCalculator liefert eine Kopie des 2D-Arrays der Hand.
func (h *Hand) CardsCalculator() CardsCalculator { return h.cardsCalculator }

// HandVal liefert die Bewertung der Hand (getHandVal() auf Folie 6).
// Beim ersten Aufruf wird sie berechnet und in der Instanzvariable gespeichert.
func (h *Hand) HandVal() HandVal {
	if h.handVal == NotValid {
		h.evaluate()
	}
	return h.handVal
}

// Value liefert das vergleichbare Norvig-Tupel der Hand.
func (h *Hand) Value() HandValue {
	h.HandVal()
	return h.value
}

// CompareTo vergleicht zwei Hände: -1 schwächer, 0 gleich (Split), 1 stärker.
func (h *Hand) CompareTo(o *Hand) int { return h.Value().Compare(o.Value()) }

// String liefert z. B. "[Kc Kh Ks Tc Ts] Full House <6, 13, 10>".
func (h *Hand) String() string {
	names := make([]string, h.size)
	for i, c := range h.cards[:h.size] {
		names[i] = c.String()
	}
	return fmt.Sprintf("[%s] %s", strings.Join(names, " "), h.Value())
}

// BestFive liefert die fünf Karten, aus denen die beste Hand besteht. Dazu werden
// alle 5-Karten-Kombinationen (bei 7 Karten: 21) bewertet und die stärkste gewählt.
func (h *Hand) BestFive() []Card {
	target := h.Value()
	var five Hand
	combo := make([]Card, MinHandSize)
	var best []Card
	forEachCombination(h.size, MinHandSize, func(idx []int) bool {
		for i, j := range idx {
			combo[i] = h.cards[j]
		}
		five.init(combo)
		if five.Value() == target {
			best = append([]Card(nil), combo...)
			return false // gefunden, abbrechen
		}
		return true
	})
	return best
}

// ---------------------------------------------------------------------------
// Bewertung (Folien 11–19). Geprüft wird von der stärksten zur schwächsten
// Kategorie; die erste, die zutrifft, ist die Bewertung der Hand.
// ---------------------------------------------------------------------------

func (h *Hand) evaluate() {
	switch {
	case h.isRoyalFlush():
		h.set(RoyalFlush, Ace)

	case h.isStraightFlush():
		suit, _ := h.flushSuit()
		h.set(StraightFlush, h.straightHigh(int(suit)))

	case h.isPoker():
		quad := h.highestRankWithSum(4, 0)
		k := h.kickers(1, quad, 0)
		h.set(Poker, quad, k[0])

	case h.isFullHouse():
		trips := h.highestRankWithSum(3, 0)
		// Paar des Full House: zweiter Drilling oder höchstes Paar – der höhere zählt.
		pair := max(h.highestRankWithSum(3, trips), h.highestRankWithSum(2, 0))
		h.set(FullHouse, trips, pair)

	case h.isFlush():
		suit, _ := h.flushSuit()
		r := h.topRanksInRow(int(suit), 5)
		h.set(Flush, r[:]...)

	case h.isStraight():
		h.set(Straight, h.straightHigh(SumRow))

	case h.isThreeOfAKind():
		trips := h.highestRankWithSum(3, 0)
		k := h.kickers(2, trips, 0)
		h.set(ThreeOfAKind, trips, k[0], k[1])

	case h.isTwoPairs():
		high := h.highestRankWithSum(2, 0)
		low := h.highestRankWithSum(2, high)
		k := h.kickers(1, high, low) // ein drittes Paar kann Kicker sein
		h.set(TwoPairs, high, low, k[0])

	case h.isOnePair():
		pair := h.highestRankWithSum(2, 0)
		k := h.kickers(3, pair, 0)
		h.set(OnePair, pair, k[0], k[1], k[2])

	default:
		r := h.topRanksInRow(SumRow, 5)
		h.set(HighCard, r[:]...)
	}
}

func (h *Hand) set(v HandVal, ranks ...Rank) {
	h.handVal = v
	h.value = newHandValue(v, ranks...)
}

// isPoker: eine Spaltensumme ist 4 (Folie 14).
func (h *Hand) isPoker() bool {
	for col := 0; col < NumRanks; col++ {
		if h.cardsCalculator[SumRow][col] == 4 {
			return true
		}
	}
	return false
}

// isFlush: eine Zeilensumme ist mindestens 5 (Folie 16; dort "== 5" für 5 Karten).
func (h *Hand) isFlush() bool {
	_, ok := h.flushSuit()
	return ok
}

// isStraight: fünf aufeinanderfolgende Ränge kommen vor (Folie 18).
func (h *Hand) isStraight() bool { return h.straightHigh(SumRow) != 0 }

// isStraightFlush: Straße innerhalb der Zeile der Flush-Farbe (Folie 19).
func (h *Hand) isStraightFlush() bool {
	suit, ok := h.flushSuit()
	return ok && h.straightHigh(int(suit)) != 0
}

// isRoyalFlush: Straight Flush von 10 bis Ass.
func (h *Hand) isRoyalFlush() bool {
	suit, ok := h.flushSuit()
	return ok && h.straightHigh(int(suit)) == Ace
}

// isFullHouse: ein Drilling und dazu ein Paar oder ein zweiter Drilling (Folie 11).
func (h *Hand) isFullHouse() bool {
	trips := h.highestRankWithSum(3, 0)
	return trips != 0 && (h.highestRankWithSum(3, trips) != 0 || h.highestRankWithSum(2, 0) != 0)
}

// isThreeOfAKind: eine Spaltensumme ist 3.
func (h *Hand) isThreeOfAKind() bool { return h.highestRankWithSum(3, 0) != 0 }

// isTwoPairs: zwei Spaltensummen sind 2 (Folie 12).
func (h *Hand) isTwoPairs() bool {
	high := h.highestRankWithSum(2, 0)
	return high != 0 && h.highestRankWithSum(2, high) != 0
}

// isOnePair: eine Spaltensumme ist 2.
func (h *Hand) isOnePair() bool { return h.highestRankWithSum(2, 0) != 0 }

// ---------------------------------------------------------------------------
// Hilfsmethoden, die das 2D-Array auslesen
// ---------------------------------------------------------------------------

// flushSuit liefert die Farbe, deren Zeilensumme ([row][13]) mindestens 5 ist.
// Bei höchstens 7 Karten kann das nur eine Farbe sein.
func (h *Hand) flushSuit() (Suit, bool) {
	for row := 0; row < NumSuits; row++ {
		if h.cardsCalculator[row][SumCol] >= 5 {
			return Suit(row), true
		}
	}
	return 0, false
}

var fiveInARow = []byte("11111")

// straightHigh sucht in einer Zeile des 2D-Arrays eine Straße und liefert
// deren höchste Karte (0 = keine Straße). Idee von Folie 18:
//
//   - Die Zeile wird als Ziffernfolge geschrieben, die Anzahl der Asse
//     zusätzlich ganz vorne, damit A-2-3-4-5 erkannt wird.
//   - Gesucht wird die Folge "11111".
//
// Anpassung für 7 Karten: Statt der Anzahl wird nur "kommt vor" (1) oder
// "kommt nicht vor" (0) geschrieben, sonst würde eine Straße mit einem Paar
// darin (z. B. "12111") nicht gefunden. Die letzte Fundstelle ist die höchste Straße.
func (h *Hand) straightHigh(row int) Rank {
	var digits [NumRanks + 1]byte
	digits[0] = presence(h.cardsCalculator[row][Ace.column()]) // Ass als "Eins"
	for col := 0; col < NumRanks; col++ {
		digits[col+1] = presence(h.cardsCalculator[row][col])
	}
	pos := bytes.LastIndex(digits[:], fiveInARow)
	if pos < 0 {
		return 0
	}
	// Position p in digits entspricht Rang p+1 (Position 0 = Ass als Eins).
	return Rank(pos + 4 + 1)
}

func presence(count int) byte {
	if count > 0 {
		return '1'
	}
	return '0'
}

// highestRankWithSum liefert den höchsten Rang, dessen Spaltensumme genau n ist,
// wobei der Rang exclude übersprungen wird (0 = keiner gefunden).
func (h *Hand) highestRankWithSum(n int, exclude Rank) Rank {
	for col := NumRanks - 1; col >= 0; col-- {
		if h.cardsCalculator[SumRow][col] == n && rankOfColumn(col) != exclude {
			return rankOfColumn(col)
		}
	}
	return 0
}

// kickers liefert die n höchsten vorhandenen Ränge ohne ex1 und ex2.
func (h *Hand) kickers(n int, ex1, ex2 Rank) [5]Rank {
	var out [5]Rank
	i := 0
	for col := NumRanks - 1; col >= 0 && i < n; col-- {
		r := rankOfColumn(col)
		if h.cardsCalculator[SumRow][col] > 0 && r != ex1 && r != ex2 {
			out[i] = r
			i++
		}
	}
	return out
}

// topRanksInRow liefert die n höchsten Ränge, die in der Zeile row vorkommen.
func (h *Hand) topRanksInRow(row, n int) [5]Rank {
	var out [5]Rank
	i := 0
	for col := NumRanks - 1; col >= 0 && i < n; col-- {
		if h.cardsCalculator[row][col] > 0 {
			out[i] = rankOfColumn(col)
			i++
		}
	}
	return out
}

// forEachCombination ruft fn für jede k-Kombination der Indizes 0..n-1 auf,
// bis fn false liefert.
func forEachCombination(n, k int, fn func(idx []int) bool) {
	idx := make([]int, k)
	var rec func(pos, start int) bool
	rec = func(pos, start int) bool {
		if pos == k {
			return fn(idx)
		}
		for i := start; i <= n-(k-pos); i++ {
			idx[pos] = i
			if !rec(pos+1, i+1) {
				return false
			}
		}
		return true
	}
	rec(0, 0)
}
