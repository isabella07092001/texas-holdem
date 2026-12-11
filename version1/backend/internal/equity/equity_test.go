package equity

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"texasholdem/internal/poker"
)

var ev = poker.NewEvaluator()

func scenario(t *testing.T, board string, hands ...string) *Scenario {
	t.Helper()
	hs := make([][]poker.Card, len(hands))
	for i, h := range hands {
		hs[i] = poker.MustParseCards(h)
	}
	s, err := NewScenario(hs, poker.MustParseCards(board), nil)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

func TestScenarioValidation(t *testing.T) {
	c := poker.MustParseCards
	tests := map[string]struct {
		hands [][]poker.Card
		board []poker.Card
	}{
		"one player":    {[][]poker.Card{c("As Ks")}, nil},
		"one hole card": {[][]poker.Card{c("As"), c("Qd Qc")}, nil},
		"duplicate":     {[][]poker.Card{c("As Ks"), c("As Qc")}, nil},
		"board dup":     {[][]poker.Card{c("As Ks"), c("Qd Qc")}, c("As 2c 3d")},
		"board too big": {[][]poker.Card{c("As Ks"), c("Qd Qc")}, c("2c 3c 4c 5c 6c 7c")},
	}
	for name, tt := range tests {
		if _, err := NewScenario(tt.hands, tt.board, nil); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestExactRiverIsDeterministic(t *testing.T) {
	s := scenario(t, "2c 7d 9h Js 3s", "As Ad", "Kc Kh")
	res, err := NewExactCalculator(ev, 0).Calculate(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	if res.Samples != 1 || res.Players[0].Win != 1 || res.Players[1].Lose != 1 {
		t.Fatalf("unexpected result %+v", res)
	}
}

func TestExactSplitPot(t *testing.T) {
	s := scenario(t, "As Ks Qs Js Ts", "2c 3d", "4h 5h")
	res, err := NewExactCalculator(ev, 0).Calculate(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range res.Players {
		if p.Tie != 1 || p.Equity != 0.5 {
			t.Fatalf("expected split, got %+v", p)
		}
	}
}

func TestExactPreflopAcesVsKings(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	s := scenario(t, "", "Ah As", "Kh Ks")
	res, err := NewExactCalculator(ev, 0).Calculate(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	if res.Samples != 1712304 { // C(48,5)
		t.Fatalf("samples = %d", res.Samples)
	}
	// Referenzwert AhAs vs KhKs (gleiche Farben): ca. 82,6 % Equity.
	if eq := res.Players[0].Equity; !near(eq, 0.826, 0.002) {
		t.Fatalf("AA equity = %.4f", eq)
	}
	if sum := res.Players[0].Equity + res.Players[1].Equity; !near(sum, 1, 1e-9) {
		t.Fatalf("equities sum to %f", sum)
	}

	// Ohne gemeinsame Farben (AcAd vs KhKs) werden KKs Flushes nicht von AA dominiert: ca. 81,3 %.
	res, err = NewExactCalculator(ev, 0).Calculate(context.Background(), scenario(t, "", "Ac Ad", "Kh Ks"))
	if err != nil {
		t.Fatal(err)
	}
	if eq := res.Players[0].Equity; !near(eq, 0.813, 0.002) {
		t.Fatalf("AcAd equity = %.4f", eq)
	}
}

func TestExactWithUnknownOpponent(t *testing.T) {
	// Flop + ein unbekannter Gegner: C(47,2) * C(45,2) Möglichkeiten.
	s := scenario(t, "Ah 7d 2c", "As Ac", "")
	calc := NewExactCalculator(ev, 0)
	if got, want := calc.Outcomes(s), uint64(1081*990); got != want {
		t.Fatalf("outcomes = %d, want %d", got, want)
	}
	res, err := calc.Calculate(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	if res.Samples != 1081*990 || res.Players[0].Equity < 0.95 {
		t.Fatalf("unexpected result: samples=%d equity=%.4f", res.Samples, res.Players[0].Equity)
	}
}

func TestMonteCarloAgreesWithExact(t *testing.T) {
	s := scenario(t, "Jh Td 2s", "Ah Kh", "Qc Qd", "9s 8s")
	exact, err := NewExactCalculator(ev, 0).Calculate(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	mc, err := NewMonteCarloCalculator(ev, 200_000).WithSeed(1).Calculate(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	if mc.Samples != 200_000 {
		t.Fatalf("samples = %d", mc.Samples)
	}
	for i := range exact.Players {
		if e, m := exact.Players[i].Equity, mc.Players[i].Equity; !near(e, m, 0.01) {
			t.Errorf("player %d: exact %.4f vs monte carlo %.4f", i, e, m)
		}
	}
}

func TestMonteCarloIsReproducibleWithSeed(t *testing.T) {
	s := scenario(t, "", "Ah Kh", "", "")
	calc := NewMonteCarloCalculator(ev, 20_000).WithSeed(99)
	a, _ := calc.Calculate(context.Background(), s)
	b, _ := calc.Calculate(context.Background(), s)
	if a.Players[0].Equity != b.Players[0].Equity {
		t.Fatal("same seed should give same result")
	}
}

func TestAutoChoosesStrategy(t *testing.T) {
	exact := NewExactCalculator(ev, 2_000_000)
	auto := NewAutoCalculator(exact, NewMonteCarloCalculator(ev, 1000))
	if _, ok := auto.Choose(scenario(t, "", "Ah As", "Kh Ks")).(*ExactCalculator); !ok {
		t.Error("heads-up preflop with known hands should be exact")
	}
	if _, ok := auto.Choose(scenario(t, "", "Ah As", "")).(*MonteCarloCalculator); !ok {
		t.Error("preflop vs unknown hand should use Monte Carlo")
	}
	if _, err := exact.Calculate(context.Background(), scenario(t, "", "Ah As", "")); !errors.Is(err, ErrTooManyOutcomes) {
		t.Errorf("expected ErrTooManyOutcomes, got %v", err)
	}
}

func TestCalculationCanBeCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	time.Sleep(2 * time.Millisecond)
	_, err := NewMonteCarloCalculator(ev, 5_000_000).Calculate(ctx, scenario(t, "", "Ah As", ""))
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline error, got %v", err)
	}
}

func TestHandDistributionSumsToOne(t *testing.T) {
	res, err := NewMonteCarloCalculator(ev, 10_000).WithSeed(3).Calculate(context.Background(), scenario(t, "", "7c 2d", ""))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range res.Players {
		var sum float64
		for _, v := range p.HandDistribution {
			sum += v
		}
		if !near(sum, 1, 1e-9) || !near(p.Win+p.Tie+p.Lose, 1, 1e-9) {
			t.Fatalf("probabilities do not sum to 1: %+v", p)
		}
	}
}

func BenchmarkMonteCarloHeadsUp(b *testing.B) {
	s, _ := NewScenario([][]poker.Card{poker.MustParseCards("Ah Kh"), nil}, nil, nil)
	calc := NewMonteCarloCalculator(ev, 100_000)
	for i := 0; i < b.N; i++ {
		_, _ = calc.Calculate(context.Background(), s)
	}
}
