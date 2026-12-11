package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"texasholdem/internal/api"
	"texasholdem/internal/equity"
	"texasholdem/internal/poker"
)

// Tests für die Frontend-Schnittstelle calcWinProb(playerCards, talon, nrOfPlayers).

func newWinProb() *equity.WinProbCalculator {
	return equity.NewWinProbCalculator(equity.NewEngine(ev, equity.DefaultEngineConfig()))
}

// calcWinProb ruft die Schnittstelle mit Karten in Textform auf.
func calcWinProb(t *testing.T, playerCards, talon string, nrOfPlayers int) float64 {
	t.Helper()
	p, err := newWinProb().CalcWinProb(context.Background(), cards(playerCards), cards(talon), nrOfPlayers)
	if err != nil {
		t.Fatalf("calcWinProb(%q, %q, %d): %v", playerCards, talon, nrOfPlayers, err)
	}
	if p < 0 || p > 1 {
		t.Fatalf("calcWinProb(%q, %q, %d) = %v, not in [0, 1]", playerCards, talon, nrOfPlayers, p)
	}
	return p
}

func TestWinProbRoyalFlushIsCertain(t *testing.T) {
	// Eigener Royal Flush am River: niemand kann gewinnen oder gleichziehen.
	for n := 2; n <= 10; n++ {
		if p := calcWinProb(t, "As Ks", "Qs Js Ts 2c 3d", n); p != 1 {
			t.Errorf("%d players: got %v, want 1", n, p)
		}
	}
}

func TestWinProbBoardPlaysSplitsEvenly(t *testing.T) {
	// Royal Flush liegt komplett im Talon: alle spielen das Board → Split zwischen n Spielern.
	for _, n := range []int{2, 3, 4} {
		if p := calcWinProb(t, "2c 3d", "As Ks Qs Js Ts", n); !near(p, 1/float64(n), 1e-9) {
			t.Errorf("%d players: got %v, want %v", n, p, 1/float64(n))
		}
	}
}

func TestWinProbAcesPreflopHeadsUp(t *testing.T) {
	// Bekannter Wert: AA gegen eine zufällige Hand ≈ 85,2 % (Monte Carlo, daher Toleranz).
	if p := calcWinProb(t, "Ah As", "", 2); !near(p, 0.852, 0.01) {
		t.Errorf("AA vs random: got %.4f, want ≈ 0.852", p)
	}
}

func TestWinProbDecreasesWithMorePlayers(t *testing.T) {
	prev := 1.0
	for _, n := range []int{2, 4, 6, 10} {
		p := calcWinProb(t, "Ah As", "", n)
		if p >= prev {
			t.Errorf("%d players: %.4f should be lower than with fewer players (%.4f)", n, p, prev)
		}
		prev = p
	}
}

func TestWinProbStrongBeatsWeak(t *testing.T) {
	talon := "Ah 7d 2c"
	set := calcWinProb(t, "As Ac", talon, 2) // Drilling Asse
	air := calcWinProb(t, "Qc 9d", talon, 2) // nur Q-hoch, kaum Draws
	if set < 0.95 || air > 0.5 || set-air < 0.4 {
		t.Errorf("top set %.4f, nothing %.4f", set, air)
	}
}

func TestWinProbMatchesEquityEngine(t *testing.T) {
	// calcWinProb muss dasselbe liefern wie der allgemeine Rechner mit
	// Spieler 0 = bekannte Hand und lauter unbekannten Gegnern.
	tests := []struct {
		hole, talon string
		n           int
	}{
		// Alle drei liegen unter der Grenze von 2 Mio. Möglichkeiten → beide rechnen exakt.
		{"Kh Qh", "Jh Th 2c", 2},       // Flop, 2 Spieler: C(47,2)·C(45,2) = 1.070.190
		{"7c 7d", "As Kd 2h 9s", 2},    // Turn, 2 Spieler: 46·C(45,2) = 45.540
		{"Ad Kc", "Ah 7d 2c 9s 3h", 3}, // River, 3 Spieler: C(45,2)·C(43,2) = 893.970
	}
	for _, tt := range tests {
		hands := make([][]poker.Card, tt.n)
		hands[0] = cards(tt.hole)
		s, err := equity.NewScenario(hands, cards(tt.talon), nil)
		if err != nil {
			t.Fatal(err)
		}
		res := exact(t, s)
		if p := calcWinProb(t, tt.hole, tt.talon, tt.n); !near(p, res.Players[0].Equity, 1e-12) {
			t.Errorf("%s on %s, %d players: calcWinProb %.6f, engine %.6f", tt.hole, tt.talon, tt.n, p, res.Players[0].Equity)
		}
	}
}

func TestWinProbDetailed(t *testing.T) {
	r, err := newWinProb().CalcWinProbDetailed(context.Background(), cards("Kh Qh"), cards("Jh Th 2c"), 2)
	if err != nil {
		t.Fatal(err)
	}
	if r.Method != equity.MethodExact || r.Samples != 1081*990 {
		t.Errorf("method %s, samples %d", r.Method, r.Samples)
	}
	// Equity = Siege + anteilige Splits (heads-up: halber Split)
	if !near(r.Probability, r.Win+r.Tie/2, 1e-12) {
		t.Errorf("probability %.6f ≠ win %.6f + tie/2 %.6f", r.Probability, r.Win, r.Tie/2)
	}
	r, err = newWinProb().CalcWinProbDetailed(context.Background(), cards("Ah As"), nil, 6)
	if err != nil || r.Method != equity.MethodMonteCarlo {
		t.Errorf("6 players preflop should use Monte Carlo, got %s (%v)", r.Method, err)
	}
}

func TestWinProbOrderOfCardsDoesNotMatter(t *testing.T) {
	a := calcWinProb(t, "Kh Qh", "Jh Th 2c", 2)
	b := calcWinProb(t, "Qh Kh", "2c Th Jh", 2)
	if a != b {
		t.Errorf("%v vs %v", a, b)
	}
}

func TestWinProbInvalidInput(t *testing.T) {
	w := newWinProb()
	tests := map[string]struct {
		hole, talon string
		n           int
	}{
		"eine Karte":           {"As", "", 2},
		"drei Karten":          {"As Ks Qs", "", 2},
		"keine Karten":         {"", "", 2},
		"Talon mit 1 Karte":    {"As Ks", "2c", 2},
		"Talon mit 2 Karten":   {"As Ks", "2c 3d", 2},
		"Talon mit 6 Karten":   {"As Ks", "2c 3d 4h 5s 6c 7d", 2},
		"ein Spieler":          {"As Ks", "", 1},
		"null Spieler":         {"As Ks", "", 0},
		"elf Spieler":          {"As Ks", "", 11},
		"doppelte Karte":       {"As Ks", "As 2c 3d", 2},
		"Paar aus einer Karte": {"As As", "", 2},
	}
	for name, tt := range tests {
		if p, err := w.CalcWinProb(context.Background(), cards(tt.hole), cards(tt.talon), tt.n); err == nil {
			t.Errorf("%s: expected error, got %v", name, p)
		}
	}
}

func TestWinProbCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := newWinProb().CalcWinProb(ctx, cards("Ah As"), nil, 10); err == nil {
		t.Error("cancelled context should abort the calculation")
	}
}

// ---------- REST: POST /api/v1/winprob ----------

func TestAPIWinProb(t *testing.T) {
	rec := do(t, newTestServer(), http.MethodPost, "/api/v1/winprob",
		`{"playerCards":["As","Ks"],"talon":["Qs","Js","Ts","2c","3d"],"nrOfPlayers":2}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var resp api.WinProbResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.WinProbability != 1 || resp.Win != 1 || resp.Method != equity.MethodExact || resp.Samples != 990 {
		t.Errorf("unexpected response %s", rec.Body)
	}
}

func TestAPIWinProbSplit(t *testing.T) {
	rec := do(t, newTestServer(), http.MethodPost, "/api/v1/winprob",
		`{"playerCards":["2c","3d"],"talon":["As","Ks","Qs","Js","Ts"],"nrOfPlayers":2}`)
	var resp struct {
		WinProbability float64 `json:"winProbability"`
		Tie            float64 `json:"tie"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || resp.WinProbability != 0.5 || resp.Tie != 1 {
		t.Errorf("status %d, body %s", rec.Code, rec.Body)
	}
}

func TestAPIWinProbErrors(t *testing.T) {
	h := newTestServer()
	for name, body := range map[string]string{
		"bad json":        `{`,
		"unknown field":   `{"playerCards":["As","Ks"],"nrOfPlayers":2,"foo":1}`,
		"bad card":        `{"playerCards":["As","Xx"],"nrOfPlayers":2}`,
		"one card":        `{"playerCards":["As"],"nrOfPlayers":2}`,
		"talon 2":         `{"playerCards":["As","Ks"],"talon":["2c","3d"],"nrOfPlayers":2}`,
		"players missing": `{"playerCards":["As","Ks"]}`,
		"players 11":      `{"playerCards":["As","Ks"],"nrOfPlayers":11}`,
		"duplicate":       `{"playerCards":["As","Ks"],"talon":["As","2c","3d"],"nrOfPlayers":2}`,
	} {
		rec := do(t, h, http.MethodPost, "/api/v1/winprob", body)
		var e api.ErrorResponse
		if rec.Code != http.StatusBadRequest || json.Unmarshal(rec.Body.Bytes(), &e) != nil || e.Error == "" {
			t.Errorf("%s: status %d, body %s", name, rec.Code, rec.Body)
		}
	}
}
