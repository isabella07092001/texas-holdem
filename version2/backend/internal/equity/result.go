package equity

import (
	"time"

	"texasholdem/internal/poker"
)

// PlayerResult enthält die Wahrscheinlichkeiten für einen Spieler (Werte 0..1).
type PlayerResult struct {
	Hole   []poker.Card
	Win    float64 // alleiniger Gewinn
	Tie    float64 // Split-Pot mit anderen Spielern
	Lose   float64
	Equity float64 // erwarteter Pot-Anteil (Win + anteilige Splits)
	// HandDistribution[k] ist die Wahrscheinlichkeit, am River den HandVal k zu halten.
	HandDistribution [poker.NumHandVals]float64
}

// Result ist das Ergebnis einer Equity-Berechnung.
type Result struct {
	Method   Method
	Samples  uint64 // Anzahl ausgewerteter Boards bzw. Simulationen
	Duration time.Duration
	Players  []PlayerResult
}

// tally zählt Showdown-Ergebnisse. Jede Goroutine besitzt einen eigenen tally;
// am Ende werden sie mit merge zusammengeführt.
type tally struct {
	samples    uint64
	wins       []uint64
	ties       []uint64
	equity     []float64
	categories [][poker.NumHandVals]uint64
	winners    []int // Puffer, vermeidet Allokationen
}

func newTally(players int) *tally {
	return &tally{
		wins:       make([]uint64, players),
		ties:       make([]uint64, players),
		equity:     make([]float64, players),
		categories: make([][poker.NumHandVals]uint64, players),
		winners:    make([]int, 0, players),
	}
}

// record wertet einen Showdown mit den Handwerten aller Spieler aus.
func (t *tally) record(values []poker.HandValue) {
	t.samples++
	var best poker.HandValue
	t.winners = t.winners[:0]
	for i, v := range values {
		t.categories[i][v.HandVal()]++
		// Vergleich der Norvig-Tupel: stärker → neuer alleiniger Bester, gleich → Split.
		if i == 0 {
			best = v
			t.winners = append(t.winners, i)
			continue
		}
		switch v.Compare(best) {
		case 1:
			best = v
			t.winners = append(t.winners[:0], i)
		case 0:
			t.winners = append(t.winners, i)
		}
	}
	if len(t.winners) == 1 {
		t.wins[t.winners[0]]++
		t.equity[t.winners[0]]++
		return
	}
	share := 1 / float64(len(t.winners))
	for _, i := range t.winners {
		t.ties[i]++
		t.equity[i] += share
	}
}

func (t *tally) merge(o *tally) {
	t.samples += o.samples
	for i := range t.wins {
		t.wins[i] += o.wins[i]
		t.ties[i] += o.ties[i]
		t.equity[i] += o.equity[i]
		for k := range t.categories[i] {
			t.categories[i][k] += o.categories[i][k]
		}
	}
}

func (t *tally) result(s *Scenario, method Method, duration time.Duration) *Result {
	res := &Result{Method: method, Samples: t.samples, Duration: duration, Players: make([]PlayerResult, len(t.wins))}
	if t.samples == 0 {
		return res
	}
	n := float64(t.samples)
	for i := range res.Players {
		p := PlayerResult{
			Hole:   s.Player(i).Hole(),
			Win:    float64(t.wins[i]) / n,
			Tie:    float64(t.ties[i]) / n,
			Equity: t.equity[i] / n,
		}
		p.Lose = max(0, 1-p.Win-p.Tie)
		for k, c := range t.categories[i] {
			p.HandDistribution[k] = float64(c) / n
		}
		res.Players[i] = p
	}
	return res
}

// showdown hält die Karten eines Durchlaufs und wertet ihn aus.
// Die Rechner schreiben fehlende Karten über die Zeiger aus slots() direkt hinein.
type showdown struct {
	evaluator poker.HandEvaluator
	holes     [][HoleCards]poker.Card
	board     [BoardSize]poker.Card
	cards     [HoleCards + BoardSize]poker.Card
	values    []poker.HandValue
}

func newShowdown(ev poker.HandEvaluator, s *Scenario) *showdown {
	sd := &showdown{
		evaluator: ev,
		holes:     make([][HoleCards]poker.Card, s.NumPlayers()),
		values:    make([]poker.HandValue, s.NumPlayers()),
	}
	for i := range sd.holes {
		copy(sd.holes[i][:], s.players[i].hole)
	}
	copy(sd.board[:], s.board)
	return sd
}

// slots liefert Zeiger auf alle noch unbekannten Karten: zuerst die Hole Cards
// unbekannter Spieler (paarweise), dann die fehlenden Boardkarten.
func (sd *showdown) slots(s *Scenario) (playerSlots [][]*poker.Card, boardSlots []*poker.Card) {
	for _, p := range s.UnknownPlayers() {
		playerSlots = append(playerSlots, []*poker.Card{&sd.holes[p][0], &sd.holes[p][1]})
	}
	for i := len(s.board); i < BoardSize; i++ {
		boardSlots = append(boardSlots, &sd.board[i])
	}
	return playerSlots, boardSlots
}

// run wertet die aktuell eingetragenen Karten aus und zählt das Ergebnis.
func (sd *showdown) run(t *tally) {
	copy(sd.cards[HoleCards:], sd.board[:])
	for i := range sd.holes {
		sd.cards[0], sd.cards[1] = sd.holes[i][0], sd.holes[i][1]
		sd.values[i] = sd.evaluator.Evaluate(sd.cards[:])
	}
	t.record(sd.values)
}
