// Package tests enthält ausführliche Black-Box-Tests für das Paket poker.
//
// Die Tests liegen in einem eigenen Paket und benutzen deshalb nur die
// öffentliche Schnittstelle (großgeschriebene Namen) von poker – genau so,
// wie andere Pakete (equity, api) es auch tun.
//
// Ausführen:
//
//	go test ./internal/Tests/            alle Tests
//	go test -short ./internal/Tests/     ohne die langsamen Vollständigkeitstests
//	go test -v ./internal/Tests/         mit Ausgabe jedes einzelnen Tests
package tests

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"texasholdem/internal/poker"
)

// cards ist eine Abkürzung für poker.MustParseCards ("As Kd 7c" → []Card).
func cards(s string) []poker.Card { return poker.MustParseCards(s) }

// card ist eine Abkürzung für poker.MustParseCard.
func card(s string) poker.Card { return poker.MustParseCard(s) }

// newRNG liefert einen Zufallsgenerator mit festem Startwert, damit jeder
// Testlauf dieselben "zufälligen" Hände erzeugt (reproduzierbar).
func newRNG(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, seed^0x9E3779B97F4A7C15)) }

// randomCards zieht n verschiedene zufällige Karten.
func randomCards(rng *rand.Rand, n int) []poker.Card {
	d := poker.NewDeck()
	d.Shuffle(rng)
	return d.Draw(n)
}

// forEachCombination ruft fn für jede k-Kombination der Indizes 0..n-1 auf.
// (Nachbau der internen Hilfsfunktion aus poker, die hier nicht sichtbar ist.)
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

// hex zeigt einen HandValue als Hexzahl, z. B. 0x6de000 (Full House, K über A).
// Nötig, weil %x bei Typen mit String()-Methode den Text statt der Zahl ausgibt.
func hex(v poker.HandValue) string { return fmt.Sprintf("%#x", uint32(v)) }
