package api

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"texasholdem/internal/equity"
	"texasholdem/internal/poker"
)

func newTestServer() http.Handler {
	ev := poker.NewEvaluator()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewServer(equity.NewEngine(ev, equity.DefaultEngineConfig()), ev, 10*time.Second, logger).Handler()
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := do(t, newTestServer(), http.MethodGet, "/api/v1/health", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ok") {
		t.Fatalf("unexpected response %d %s", rec.Code, rec.Body)
	}
}

func TestEquityEndpoint(t *testing.T) {
	body := `{"players":[{"cards":["As","Ks"]},{"cards":["Qh","Qd"]}],"board":["2c","7d","Js"]}`
	rec := do(t, newTestServer(), http.MethodPost, "/api/v1/equity", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var resp EquityResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Method != equity.MethodExact || resp.Samples != 990 || len(resp.Players) != 2 {
		t.Fatalf("unexpected response %+v", resp)
	}
	if resp.Players[1].Equity < 0.6 {
		t.Errorf("QQ should be ahead on 2-7-J, got %.3f", resp.Players[1].Equity)
	}
	if _, ok := resp.Players[0].HandDistribution["Flush"]; !ok {
		t.Error("hand distribution missing")
	}
}

func TestEquityEndpointMonteCarlo(t *testing.T) {
	body := `{"players":[{"cards":["As","Ks"]},{"cards":[]},{"cards":[]}],"method":"montecarlo","iterations":5000}`
	rec := do(t, newTestServer(), http.MethodPost, "/api/v1/equity", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var resp EquityResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Method != equity.MethodMonteCarlo || resp.Samples != 5000 {
		t.Fatalf("unexpected response %+v", resp)
	}
}

func TestEquityEndpointErrors(t *testing.T) {
	h := newTestServer()
	tests := map[string]struct {
		body   string
		status int
	}{
		"invalid json":   {`{`, http.StatusBadRequest},
		"unknown field":  {`{"foo":1}`, http.StatusBadRequest},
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
		var e ErrorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil || e.Error == "" {
			t.Errorf("%s: missing error message", name)
		}
	}
}

func TestEvaluateEndpoint(t *testing.T) {
	rec := do(t, newTestServer(), http.MethodPost, "/api/v1/evaluate", `{"cards":["As","Ks","Qs","Js","Ts","2d","3c"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var resp struct {
		Category string   `json:"category"`
		BestFive []string `json:"bestFive"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Category != "Straight Flush" || len(resp.BestFive) != 5 {
		t.Fatalf("unexpected response %s", rec.Body)
	}
}

func TestCORSPreflight(t *testing.T) {
	rec := do(t, newTestServer(), http.MethodOptions, "/api/v1/equity", "")
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("unexpected preflight response %d", rec.Code)
	}
}
