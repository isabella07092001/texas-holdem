package tests

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"texasholdem/internal/equity"
	"texasholdem/internal/poker"
)

var ev = poker.NewEvaluator()

// scenario baut eine Spielsituation; "" als Hand bedeutet unbekannter Spieler.
func scenario(t *testing.T, board string, hands ...string) *equity.Scenario {
	t.Helper()
	hs := make([][]poker.Card, len(hands))
	for i, h := range hands {
		hs[i] = cards(h)
	}
	s, err := equity.NewScenario(hs, cards(board), nil)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

func exact(t *testing.T, s *equity.Scenario) *equity.Result {
	t.Helper()
	res, err := equity.NewExactCalculator(ev, 0).Calculate(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// ---------- Scenario ----------

func TestScenarioValidation(t *testing.T) {
	c := cards
	tests := map[string]struct {
		hands       [][]poker.Card
		board, dead []poker.Card
	}{
		"ein Spieler":           {[][]poker.Card{c("As Ks")}, nil, nil},
		"elf Spieler":           {make([][]poker.Card, 11), nil, nil},
		"eine Hole Card":        {[][]poker.Card{c("As"), c("Qd Qc")}, nil, nil},
		"drei Hole Cards":       {[][]poker.Card{c("As Ks Qs"), c("Qd Qc")}, nil, nil},
		"doppelt bei Spielern":  {[][]poker.Card{c("As Ks"), c("As Qc")}, nil, nil},
		"doppelt auf dem Board": {[][]poker.Card{c("As Ks"), c("Qd Qc")}, c("As 2c 3d"), nil},
		"doppelt bei toten":     {[][]poker.Card{c("As Ks"), c("Qd Qc")}, nil, c("Ks")},
		"Board zu groß":         {[][]poker.Card{c("As Ks"), c("Qd Qc")}, c("2c 3c 4c 5c 6c 7c"), nil},
		"ungültige Karte":       {[][]poker.Card{{poker.Card{}, card("As")}, c("Qd Qc")}, nil, nil},
		"zu wenige Restkarten":  {make([][]poker.Card, 10), nil, poker.NewDeck().Cards()[:40]},
	}
	for name, tt := range tests {
		if _, err := equity.NewScenario(tt.hands, tt.board, tt.dead); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestScenarioAccessors(t *testing.T) {
	s, err := equity.NewScenario([][]poker.Card{cards("As Ks"), nil, nil}, cards("2c 7d Js"), cards("3h"))
	if err != nil {
		t.Fatal(err)
	}
	if s.NumPlayers() != 3 || s.MissingBoardCards() != 2 {
		t.Errorf("NumPlayers %d, MissingBoardCards %d", s.NumPlayers(), s.MissingBoardCards())
	}
	if u := s.UnknownPlayers(); len(u) != 2 || u[0] != 1 || u[1] != 2 {
		t.Errorf("UnknownPlayers = %v", u)
	}
	if !s.Player(0).Known() || s.Player(1).Known() {
		t.Error("Known() is wrong")
	}
	if got := len(s.RemainingDeck()); got != 52-2-3-1 {
		t.Errorf("RemainingDeck has %d cards", got)
	}
	b := s.Board()
	b[0] = card("Ah")
	if s.Board()[0] != card("2c") {
		t.Error("Board() must return a copy")
	}
	if len(s.Dead()) != 1 {
		t.Error("Dead() is wrong")
	}
}

// ---------- Methoden und Engine ----------

func TestParseMethod(t *testing.T) {
	for in, want := range map[string]equity.Method{"": equity.MethodAuto, "auto": equity.MethodAuto, "EXACT": equity.MethodExact, " montecarlo ": equity.MethodMonteCarlo} {
		if got, err := equity.ParseMethod(in); err != nil || got != want {
			t.Errorf("ParseMethod(%q) = %v, %v", in, got, err)
		}
	}
	if _, err := equity.ParseMethod("magic"); err == nil {
		t.Error("unknown method should fail")
	}
}

func TestEngineCalculator(t *testing.T) {
	e := equity.NewEngine(ev, equity.DefaultEngineConfig())
	if c, err := e.Calculator(equity.MethodExact, 0); err != nil || c == nil {
		t.Errorf("exact: %v", err)
	}
	if c, err := e.Calculator(equity.MethodMonteCarlo, 1000); err != nil || c.(*equity.MonteCarloCalculator).Iterations() != 1000 {
		t.Errorf("montecarlo: %v", err)
	}
	if c, err := e.Calculator(equity.MethodMonteCarlo, 0); err != nil || c.(*equity.MonteCarloCalculator).Iterations() != equity.DefaultEngineConfig().DefaultIterations {
		t.Error("iterations ≤ 0 should use the default")
	}
	if _, ok := mustCalc(t, e, equity.MethodAuto).(*equity.AutoCalculator); !ok {
		t.Error("auto should give an AutoCalculator")
	}
	if _, err := e.Calculator(equity.MethodMonteCarlo, 999_999_999); err == nil {
		t.Error("too many iterations should fail")
	}
	if _, err := e.Calculator("magic", 0); err == nil {
		t.Error("unknown method should fail")
	}
}

func mustCalc(t *testing.T, e *equity.Engine, m equity.Method) equity.Calculator {
	t.Helper()
	c, err := e.Calculator(m, 0)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// ---------- Exakte Berechnung ----------

func TestExactRiverIsDeterministic(t *testing.T) {
	res := exact(t, scenario(t, "2c 7d 9h Js 3s", "As Ad", "Kc Kh"))
	if res.Samples != 1 || res.Players[0].Win != 1 || res.Players[1].Lose != 1 {
		t.Fatalf("unexpected result %+v", res)
	}
	if res.Method != equity.MethodExact {
		t.Errorf("method = %s", res.Method)
	}
}

func TestExactSplitPotRoyalFlushOnBoard(t *testing.T) {
	res := exact(t, scenario(t, "As Ks Qs Js Ts", "2c 3d", "4h 5h"))
	for i, p := range res.Players {
		if p.Tie != 1 || p.Equity != 0.5 || p.HandDistribution[poker.RoyalFlush] != 1 {
			t.Errorf("player %d: expected split with royal flush, got %+v", i, p)
		}
	}
}

func TestExactThreeWaySplit(t *testing.T) {
	res := exact(t, scenario(t, "As Ks Qs Js Ts", "2c 3d", "4h 5h", "6c 7d"))
	for i, p := range res.Players {
		if !near(p.Equity, 1.0/3, 1e-12) {
			t.Errorf("player %d equity %.4f, want 1/3", i, p.Equity)
		}
	}
}

func TestExactPreflopAcesVsKings(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	res := exact(t, scenario(t, "", "Ah As", "Kh Ks"))
	if res.Samples != 1712304 { // C(48,5)
		t.Fatalf("samples = %d", res.Samples)
	}
	// Referenzwerte: AhAs vs KhKs ≈ 82,6 %, AcAd vs KhKs ≈ 81,3 % (KK hat eigene Flush-Chancen).
	if eq := res.Players[0].Equity; !near(eq, 0.826, 0.002) {
		t.Errorf("AhAs equity = %.4f", eq)
	}
	res = exact(t, scenario(t, "", "Ac Ad", "Kh Ks"))
	if eq := res.Players[0].Equity; !near(eq, 0.813, 0.002) {
		t.Errorf("AcAd equity = %.4f", eq)
	}
}

func TestExactWithUnknownOpponent(t *testing.T) {
	s := scenario(t, "Ah 7d 2c", "As Ac", "")
	calc := equity.NewExactCalculator(ev, 0)
	if got := calc.Outcomes(s); got != 1081*990 { // C(47,2) · C(45,2)
		t.Fatalf("outcomes = %d", got)
	}
	res := exact(t, s)
	if res.Players[0].Equity < 0.95 {
		t.Errorf("top set should be > 95 %%, got %.4f", res.Players[0].Equity)
	}
}

func TestExactOutcomes(t *testing.T) {
	calc := equity.NewExactCalculator(ev, 0)
	tests := []struct {
		s    *equity.Scenario
		want uint64
	}{
		{scenario(t, "", "Ah As", "Kh Ks"), 1712304},         // C(48,5)
		{scenario(t, "2c 7d Js", "Ah As", "Kh Ks"), 990},     // C(45,2)
		{scenario(t, "2c 7d Js 9h", "Ah As", "Kh Ks"), 44},   // C(44,1)
		{scenario(t, "2c 7d Js 9h 3s", "Ah As", "Kh Ks"), 1}, // River
	}
	for _, tt := range tests {
		if got := calc.Outcomes(tt.s); got != tt.want {
			t.Errorf("outcomes = %d, want %d", got, tt.want)
		}
	}
}

func TestExactLimit(t *testing.T) {
	calc := equity.NewExactCalculator(ev, 1000)
	_, err := calc.Calculate(context.Background(), scenario(t, "", "Ah As", "Kh Ks"))
	if !errors.Is(err, equity.ErrTooManyOutcomes) {
		t.Errorf("expected ErrTooManyOutcomes, got %v", err)
	}
}

func TestDeadCardsChangeTheResult(t *testing.T) {
	// Hero braucht für den Flush ein Herz; tote Herzen verringern die Chance.
	without := exact(t, scenario(t, "2h 7h Kc 9s", "Ah 5h", "Kd Ks"))
	s, err := equity.NewScenario([][]poker.Card{cards("Ah 5h"), cards("Kd Ks")}, cards("2h 7h Kc 9s"), cards("3h 4h 6h"))
	if err != nil {
		t.Fatal(err)
	}
	with := exact(t, s)
	if with.Samples != 41 || without.Samples != 44 {
		t.Errorf("samples: %d with dead cards, %d without", with.Samples, without.Samples)
	}
	if with.Players[0].Equity >= without.Players[0].Equity {
		t.Errorf("dead hearts should lower the flush draw: %.4f vs %.4f", with.Players[0].Equity, without.Players[0].Equity)
	}
}

// ---------- Monte Carlo ----------

func TestMonteCarloAgreesWithExact(t *testing.T) {
	s := scenario(t, "Jh Td 2s", "Ah Kh", "Qc Qd", "9s 8s")
	ex := exact(t, s)
	mc, err := equity.NewMonteCarloCalculator(ev, 200_000).WithSeed(1).Calculate(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	if mc.Samples != 200_000 || mc.Method != equity.MethodMonteCarlo {
		t.Fatalf("samples = %d, method = %s", mc.Samples, mc.Method)
	}
	for i := range ex.Players {
		if e, m := ex.Players[i].Equity, mc.Players[i].Equity; !near(e, m, 0.01) {
			t.Errorf("player %d: exact %.4f vs monte carlo %.4f", i, e, m)
		}
	}
}

func TestMonteCarloReproducible(t *testing.T) {
	s := scenario(t, "", "Ah Kh", "", "")
	calc := equity.NewMonteCarloCalculator(ev, 20_000).WithSeed(99)
	a, _ := calc.Calculate(context.Background(), s)
	b, _ := calc.Calculate(context.Background(), s)
	if a.Players[0].Equity != b.Players[0].Equity {
		t.Error("same seed must give the same result")
	}
	single, _ := calc.WithWorkers(1).Calculate(context.Background(), s)
	if single.Samples != 20_000 {
		t.Errorf("single worker samples = %d", single.Samples)
	}
}

func TestMonteCarloSymmetricUnknownPlayers(t *testing.T) {
	// Lauter unbekannte Hände: jeder Spieler hat im Mittel 1/n Equity.
	res, err := equity.NewMonteCarloCalculator(ev, 100_000).WithSeed(5).Calculate(context.Background(), scenario(t, "", "", "", ""))
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range res.Players {
		if !near(p.Equity, 1.0/3, 0.01) {
			t.Errorf("player %d equity %.4f, want ≈ 1/3", i, p.Equity)
		}
	}
}

func TestCalculationCanBeCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	time.Sleep(2 * time.Millisecond)
	_, err := equity.NewMonteCarloCalculator(ev, 5_000_000).Calculate(ctx, scenario(t, "", "Ah As", ""))
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected deadline error, got %v", err)
	}
	_, err = equity.NewExactCalculator(ev, 0).Calculate(ctx, scenario(t, "", "Ah As", "Kh Ks"))
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("exact: expected deadline error, got %v", err)
	}
}

// ---------- Auto ----------

func TestAutoChoosesStrategy(t *testing.T) {
	ex := equity.NewExactCalculator(ev, 2_000_000)
	auto := equity.NewAutoCalculator(ex, equity.NewMonteCarloCalculator(ev, 1000))
	if _, ok := auto.Choose(scenario(t, "", "Ah As", "Kh Ks")).(*equity.ExactCalculator); !ok {
		t.Error("heads-up preflop with known hands should be exact")
	}
	if _, ok := auto.Choose(scenario(t, "", "Ah As", "")).(*equity.MonteCarloCalculator); !ok {
		t.Error("preflop vs unknown hand should use Monte Carlo")
	}
	if _, ok := auto.Choose(scenario(t, "Ah 7d 2c", "As Ac", "")).(*equity.ExactCalculator); !ok {
		t.Error("flop vs unknown hand should be exact")
	}
}

// ---------- Ergebnis ----------

func TestProbabilitiesSumToOne(t *testing.T) {
	res, err := equity.NewMonteCarloCalculator(ev, 20_000).WithSeed(3).Calculate(context.Background(), scenario(t, "", "7c 2d", "", ""))
	if err != nil {
		t.Fatal(err)
	}
	var equitySum float64
	for _, p := range res.Players {
		var dist float64
		for _, v := range p.HandDistribution {
			dist += v
		}
		if !near(dist, 1, 1e-9) || !near(p.Win+p.Tie+p.Lose, 1, 1e-9) {
			t.Errorf("probabilities do not sum to 1: %+v", p)
		}
		equitySum += p.Equity
	}
	if !near(equitySum, 1, 1e-9) {
		t.Errorf("equities sum to %.6f", equitySum)
	}
}

func TestHandDistributionUsesHandVal(t *testing.T) {
	// Hero hat schon einen Poker auf dem Turn: am River immer mindestens Poker.
	res := exact(t, scenario(t, "9c 9d 2s Kh", "9h 9s", "Ah Ad"))
	d := res.Players[0].HandDistribution
	if d[poker.Poker] != 1 {
		t.Errorf("hero should always hold Poker, got %v", d)
	}
	if res.Players[0].Win != 1 {
		t.Errorf("quads cannot lose here, win = %.4f", res.Players[0].Win)
	}
}

func BenchmarkMonteCarloHeadsUp(b *testing.B) {
	s, _ := equity.NewScenario([][]poker.Card{cards("Ah Kh"), nil}, nil, nil)
	calc := equity.NewMonteCarloCalculator(ev, 100_000)
	for i := 0; i < b.N; i++ {
		_, _ = calc.Calculate(context.Background(), s)
	}
}
