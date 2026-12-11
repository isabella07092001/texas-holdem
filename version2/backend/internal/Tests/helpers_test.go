// Package tests enthält ausführliche Black-Box-Tests für alle Pakete des
// Backends (poker, equity, api). Die Tests benutzen nur die öffentliche
// Schnittstelle – genau so, wie andere Pakete oder das Frontend es tun.
//
// Ausführen (im Ordner backend):
//
//	go test ./internal/Tests/              alle Tests (inkl. 133 Mio. 7-Karten-Hände, ca. 1 Minute)
//	go test -short ./internal/Tests/       ohne die langsamen Vollständigkeitstests
//	go test -v -run Calculator ./internal/Tests/   nur die Tests zum 2D-Array, mit Ausgabe
package tests

import (
	"fmt"
	"math/rand/v2"
	"sort"
	"testing"

	"texasholdem/internal/poker"
)

// cards ist eine Abkürzung für poker.MustParseCards ("As Kd 7c" → []Card).
func cards(s string) []poker.Card { return poker.MustParseCards(s) }

// card ist eine Abkürzung für poker.MustParseCard.
func card(s string) poker.Card { return poker.MustParseCard(s) }

// hand erzeugt eine Hand und bricht den Test bei einem Fehler ab.
func hand(t testing.TB, s string) *poker.Hand {
	t.Helper()
	h, err := poker.NewHand(cards(s)...)
	if err != nil {
		t.Fatalf("NewHand(%q): %v", s, err)
	}
	return h
}

// newRNG liefert einen Zufallsgenerator mit festem Startwert (reproduzierbar).
func newRNG(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, seed^0x9E3779B97F4A7C15)) }

// randomCards zieht n verschiedene zufällige Karten.
func randomCards(rng *rand.Rand, n int) []poker.Card {
	d := poker.NewDeck()
	d.Shuffle(rng)
	return d.Draw(n)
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

// expectPanic schlägt fehl, wenn fn keine Panic auslöst.
func expectPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s: expected panic", name)
		}
	}()
	fn()
}

// ---------------------------------------------------------------------------
// Referenz-Evaluator
//
// Eine bewusst ganz andere, einfache Umsetzung (nach Peter Norvigs Idee):
// Ränge nach (Anzahl, Rang) sortieren und das Muster der Anzahlen ablesen.
// Er kennt kein 2D-Array und dient als unabhängige Gegenprobe.
// ---------------------------------------------------------------------------

// referenceTuple bewertet genau 5 Karten und liefert das Norvig-Tupel.
func referenceTuple(cs []poker.Card) []int {
	count := map[int]int{}
	sameSuit := true
	for _, c := range cs {
		count[int(c.Rank())]++
		if c.Suit() != cs[0].Suit() {
			sameSuit = false
		}
	}
	// Gruppen: zuerst nach Anzahl, dann nach Rang absteigend.
	groups := make([]int, 0, len(count))
	for r := range count {
		groups = append(groups, r)
	}
	sort.Slice(groups, func(i, j int) bool {
		if count[groups[i]] != count[groups[j]] {
			return count[groups[i]] > count[groups[j]]
		}
		return groups[i] > groups[j]
	})
	pattern := ""
	for _, r := range groups {
		pattern += fmt.Sprint(count[r])
	}

	straightHigh := 0
	if len(groups) == 5 {
		if groups[0]-groups[4] == 4 {
			straightHigh = groups[0]
		} else if groups[0] == 14 && groups[1] == 5 { // A-5-4-3-2
			straightHigh = 5
		}
	}

	tuple := func(v poker.HandVal, ranks ...int) []int { return append([]int{int(v)}, ranks...) }
	switch {
	case straightHigh == 14 && sameSuit:
		return tuple(poker.RoyalFlush, 14)
	case straightHigh > 0 && sameSuit:
		return tuple(poker.StraightFlush, straightHigh)
	case pattern == "41":
		return tuple(poker.Poker, groups...)
	case pattern == "32":
		return tuple(poker.FullHouse, groups...)
	case sameSuit:
		return tuple(poker.Flush, groups...)
	case straightHigh > 0:
		return tuple(poker.Straight, straightHigh)
	case pattern == "311":
		return tuple(poker.ThreeOfAKind, groups...)
	case pattern == "221":
		return tuple(poker.TwoPairs, groups...)
	case pattern == "2111":
		return tuple(poker.OnePair, groups...)
	}
	return tuple(poker.HighCard, groups...)
}

// referenceBest bewertet 5 bis 7 Karten, indem alle 5-Karten-Kombinationen
// mit referenceTuple bewertet werden und das größte Tupel gewinnt.
func referenceBest(cs []poker.Card) []int {
	var best []int
	five := make([]poker.Card, 5)
	forEachCombination(len(cs), 5, func(idx []int) {
		for i, j := range idx {
			five[i] = cs[j]
		}
		if t := referenceTuple(five); best == nil || compareTuples(t, best) > 0 {
			best = t
		}
	})
	return best
}

// compareTuples vergleicht zwei Tupel lexikografisch.
func compareTuples(a, b []int) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			if a[i] < b[i] {
				return -1
			}
			return 1
		}
	}
	return len(a) - len(b)
}

func equalTuples(a, b []int) bool { return compareTuples(a, b) == 0 && len(a) == len(b) }
