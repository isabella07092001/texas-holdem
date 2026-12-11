package tests

import (
	"runtime"
	"sync"
	"testing"

	"texasholdem/internal/poker"
)

// Vollständigkeitstests: Es werden ALLE möglichen Hände bewertet und die
// Häufigkeiten mit den bekannten Werten der Kombinatorik verglichen.
// Sie sind langsam und werden mit "go test -short" übersprungen.

// TestFiveCardFrequencies – alle C(52,5) = 2.598.960 Hände aus 5 Karten.
func TestFiveCardFrequencies(t *testing.T) {
	if testing.Short() {
		t.Skip("slow: evaluates all 2,598,960 five-card hands")
	}
	ev := poker.NewEvaluator()
	deck := poker.NewDeck().Cards()
	var counts [poker.NumHandVals]int
	distinct := map[poker.HandValue]struct{}{}
	five := make([]poker.Card, 5)
	forEachCombination(len(deck), 5, func(idx []int) {
		for i, j := range idx {
			five[i] = deck[j]
		}
		v := ev.Evaluate(five)
		counts[v.HandVal()]++
		distinct[v] = struct{}{}
	})
	want := [poker.NumHandVals]int{
		1302540, // High Card
		1098240, // One Pair
		123552,  // Two Pairs
		54912,   // Three of a Kind
		10200,   // Straight
		5108,    // Flush
		3744,    // Full House
		624,     // Poker
		36,      // Straight Flush (ohne Royal Flush)
		4,       // Royal Flush (eine pro Farbe)
	}
	for v := range counts {
		if counts[v] != want[v] {
			t.Errorf("%s: got %d, want %d", poker.HandVal(v), counts[v], want[v])
		}
	}
	// Unter allen 5-Karten-Händen gibt es genau 7.462 verschieden starke Hände.
	if len(distinct) != 7462 {
		t.Errorf("got %d distinct hand values, want 7462", len(distinct))
	}
}

// TestFiveCardHandsMatchReference – jede der 2.598.960 Hände wird zusätzlich mit
// dem unabhängigen Referenz-Evaluator verglichen (gleiches Norvig-Tupel).
func TestFiveCardHandsMatchReference(t *testing.T) {
	if testing.Short() {
		t.Skip("slow: compares all 2,598,960 five-card hands with the reference")
	}
	ev := poker.NewEvaluator()
	deck := poker.NewDeck().Cards()
	five := make([]poker.Card, 5)
	failures := 0
	forEachCombination(len(deck), 5, func(idx []int) {
		if failures >= 5 {
			return
		}
		for i, j := range idx {
			five[i] = deck[j]
		}
		if got, want := ev.Evaluate(five).Tuple(), referenceTuple(five); !equalTuples(got, want) {
			t.Errorf("%v: 2D array %v, reference %v", five, got, want)
			failures++
		}
	})
}

// TestSevenCardFrequenciesSlide4 – alle C(52,7) = 133.784.560 Hände aus 7 Karten,
// verglichen mit der Tabelle auf Folie 4 (Texas-Hold'em-Wikipedia).
// Die Arbeit wird nach der ersten Karte auf alle CPU-Kerne verteilt.
func TestSevenCardFrequenciesSlide4(t *testing.T) {
	if testing.Short() {
		t.Skip("slow: evaluates all 133,784,560 seven-card hands")
	}
	deck := poker.NewDeck().Cards()
	var mu sync.Mutex
	var total [poker.NumHandVals]int64

	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < runtime.NumCPU(); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ev := poker.NewEvaluator()
			var local [poker.NumHandVals]int64
			h := make([]poker.Card, 7)
			for a := range jobs {
				h[0] = deck[a]
				for b := a + 1; b < 52; b++ {
					h[1] = deck[b]
					for c := b + 1; c < 52; c++ {
						h[2] = deck[c]
						for d := c + 1; d < 52; d++ {
							h[3] = deck[d]
							for e := d + 1; e < 52; e++ {
								h[4] = deck[e]
								for f := e + 1; f < 52; f++ {
									h[5] = deck[f]
									for g := f + 1; g < 52; g++ {
										h[6] = deck[g]
										local[ev.Evaluate(h).HandVal()]++
									}
								}
							}
						}
					}
				}
			}
			mu.Lock()
			for i := range total {
				total[i] += local[i]
			}
			mu.Unlock()
		}()
	}
	for a := 0; a <= 52-7; a++ {
		jobs <- a
	}
	close(jobs)
	wg.Wait()

	// Folie 4, Spalte "Kombinationen"
	want := [poker.NumHandVals]int64{
		23294460, // High Card
		58627800, // Ein Paar
		31433400, // Zwei Paare
		6461620,  // Drilling
		6180020,  // Straße
		4047644,  // Flush
		3473184,  // Full House
		224848,   // Vierling, Poker
		37260,    // Straight Flush
		4324,     // Royal Flush
	}
	var sum int64
	for v := range total {
		sum += total[v]
		if total[v] != want[v] {
			t.Errorf("%s: got %d, want %d (slide 4)", poker.HandVal(v), total[v], want[v])
		}
	}
	if sum != 133784560 {
		t.Errorf("evaluated %d hands, want 133,784,560", sum)
	}
}
