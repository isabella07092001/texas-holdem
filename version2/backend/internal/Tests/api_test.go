package tests

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"texasholdem/internal/api"
	"texasholdem/internal/equity"
)

// Tests der HTTP-Schnittstelle, die das Flutter-Frontend benutzt.

func newTestServer() http.Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return api.NewServer(equity.NewEngine(ev, equity.DefaultEngineConfig()), 10*time.Second, logger).Handler()
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAPIHealth(t *testing.T) {
	rec := do(t, newTestServer(), http.MethodGet, "/api/v1/health", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ok") {
		t.Fatalf("unexpected response %d %s", rec.Code, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q", ct)
	}
}

func TestAPIEquityExact(t *testing.T) {
	body := `{"players":[{"cards":["As","Ks"]},{"cards":["Qh","Qd"]}],"board":["2c","7d","Js"]}`
	rec := do(t, newTestServer(), http.MethodPost, "/api/v1/equity", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var resp api.EquityResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Method != equity.MethodExact || resp.Samples != 990 || len(resp.Players) != 2 {
		t.Fatalf("unexpected response %+v", resp)
	}
	if resp.Players[1].Equity < 0.6 {
		t.Errorf("QQ should be ahead on 2-7-J, got %.3f", resp.Players[1].Equity)
	}
	// Die Verteilung benutzt die Namen des HandVal-Aufzähltyps.
	dist := resp.Players[0].HandDistribution
	for _, name := range []string{"High Card", "One Pair", "Two Pairs", "Three of a Kind", "Straight", "Flush", "Full House", "Poker", "Straight Flush", "Royal Flush"} {
		if _, ok := dist[name]; !ok {
			t.Errorf("hand distribution misses %q", name)
		}
	}
	if _, ok := dist["Not Valid"]; ok || len(dist) != 10 {
		t.Errorf("distribution must contain exactly the 10 valid HandVals, got %v", dist)
	}
}

func TestAPIEquityMonteCarlo(t *testing.T) {
	body := `{"players":[{"cards":["As","Ks"]},{"cards":[]},{"cards":[]}],"method":"montecarlo","iterations":5000}`
	rec := do(t, newTestServer(), http.MethodPost, "/api/v1/equity", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var resp api.EquityResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Method != equity.MethodMonteCarlo || resp.Samples != 5000 || len(resp.Players) != 3 {
		t.Fatalf("unexpected response %+v", resp)
	}
	if len(resp.Players[1].Cards) != 0 {
		t.Error("unknown player should have no cards in the response")
	}
}

func TestAPIEquityErrors(t *testing.T) {
	h := newTestServer()
	tests := map[string]struct {
		body   string
		status int
	}{
		"invalid json":   {`{`, http.StatusBadRequest},
		"unknown field":  {`{"foo":1}`, http.StatusBadRequest},
		"one player":     {`{"players":[{"cards":["As","Ks"]}]}`, http.StatusBadRequest},
		"bad card":       {`{"players":[{"cards":["Xx","Ks"]},{"cards":[]}]}`, http.StatusBadRequest},
		"duplicate card": {`{"players":[{"cards":["As","Ks"]},{"cards":["As","Qd"]}]}`, http.StatusBadRequest},
		"bad method":     {`{"players":[{"cards":["As","Ks"]},{"cards":[]}],"method":"magic"}`, http.StatusBadRequest},
		"too many iter":  {`{"players":[{"cards":["As","Ks"]},{"cards":[]}],"iterations":999999999}`, http.StatusBadRequest},
		"exact too big":  {`{"players":[{"cards":["As","Ks"]},{"cards":[]}],"method":"exact"}`, http.StatusUnprocessableEntity},
	}
	for name, tt := range tests {
		rec := do(t, h, http.MethodPost, "/api/v1/equity", tt.body)
		if rec.Code != tt.status {
			t.Errorf("%s: status %d, want %d (%s)", name, rec.Code, tt.status, rec.Body)
		}
		var e api.ErrorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil || e.Error == "" {
			t.Errorf("%s: missing error message", name)
		}
	}
}

// evaluateResponse spiegelt das JSON von /api/v1/evaluate so, wie es das Frontend liest.
type evaluateResponse struct {
	HandVal         string   `json:"handVal"`
	Tuple           []int    `json:"tuple"`
	BestFive        []string `json:"bestFive"`
	CardsCalculator [][]int  `json:"cardsCalculator"`
}

func evaluate(t *testing.T, cardsJSON string) evaluateResponse {
	t.Helper()
	rec := do(t, newTestServer(), http.MethodPost, "/api/v1/evaluate", `{"cards":`+cardsJSON+`}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var resp evaluateResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestAPIEvaluateRoyalFlush(t *testing.T) {
	resp := evaluate(t, `["As","Ks","Qs","Js","Ts","2d","3c"]`)
	if resp.HandVal != "Royal Flush" || len(resp.Tuple) != 2 || resp.Tuple[0] != 9 || resp.Tuple[1] != 14 {
		t.Fatalf("unexpected response %+v", resp)
	}
	if got := strings.Join(resp.BestFive, " "); len(resp.BestFive) != 5 || strings.Contains(got, "2d") || strings.Contains(got, "3c") {
		t.Errorf("bestFive = %v", resp.BestFive)
	}
}

// Folie 11 über die API: Das Frontend bekommt das 2D-Array mit allen Summen.
func TestAPIEvaluateReturnsCardsCalculator(t *testing.T) {
	resp := evaluate(t, `["Kc","Kh","Ks","10c","Ts"]`)
	if resp.HandVal != "Full House" || len(resp.Tuple) != 3 || resp.Tuple[1] != 13 || resp.Tuple[2] != 10 {
		t.Fatalf("unexpected response %+v", resp)
	}
	c := resp.CardsCalculator
	if len(c) != 5 || len(c[0]) != 14 {
		t.Fatalf("cardsCalculator has wrong shape: %v", c)
	}
	if c[4][11] != 3 || c[4][8] != 2 || c[4][13] != 5 || c[0][13] != 2 || c[1][13] != 0 {
		t.Errorf("cardsCalculator differs from slide 11: %v", c)
	}
}

func TestAPIEvaluateErrors(t *testing.T) {
	h := newTestServer()
	for name, body := range map[string]string{
		"too few":   `{"cards":["As","Ks","Qs","Js"]}`,
		"too many":  `{"cards":["As","Ks","Qs","Js","Ts","9s","8s","7s"]}`,
		"duplicate": `{"cards":["As","As","Qs","Js","Ts"]}`,
		"bad card":  `{"cards":["As","Xx","Qs","Js","Ts"]}`,
		"bad json":  `{"cards":`,
	} {
		if rec := do(t, h, http.MethodPost, "/api/v1/evaluate", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", name, rec.Code)
		}
	}
}

func TestAPIWrongMethodAndPath(t *testing.T) {
	h := newTestServer()
	if rec := do(t, h, http.MethodGet, "/api/v1/equity", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /equity: status %d", rec.Code)
	}
	if rec := do(t, h, http.MethodGet, "/api/v1/nothing", ""); rec.Code != http.StatusNotFound {
		t.Errorf("unknown path: status %d", rec.Code)
	}
}

func TestAPICORS(t *testing.T) {
	h := newTestServer()
	rec := do(t, h, http.MethodOptions, "/api/v1/equity", "")
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("unexpected preflight response %d", rec.Code)
	}
	if rec := do(t, h, http.MethodGet, "/api/v1/health", ""); rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("normal responses need the CORS header too (Flutter Web)")
	}
}
