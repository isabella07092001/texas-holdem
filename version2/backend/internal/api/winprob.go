package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"texasholdem/internal/equity"
	"texasholdem/internal/poker"
)

// WinProbRequest ist der Body von POST /api/v1/winprob, also der Aufruf
// calcWinProb(playerCards, talon, nrOfPlayers) aus dem Frontend.
type WinProbRequest struct {
	PlayerCards []string `json:"playerCards"` // genau 2 Karten, z. B. ["As","Kd"]
	Talon       []string `json:"talon"`       // 0, 3, 4 oder 5 offene Karten
	NrOfPlayers int      `json:"nrOfPlayers"` // Spieler am Tisch inkl. des eigenen (2–10)
}

// WinProbResponse ist die Antwort von POST /api/v1/winprob.
type WinProbResponse struct {
	WinProbability float64       `json:"winProbability"` // 0 … 1 (Equity, Split-Pots anteilig)
	Win            float64       `json:"win"`            // allein gewonnen
	Tie            float64       `json:"tie"`            // Split-Pot
	Method         equity.Method `json:"method"`         // exact oder montecarlo
	Samples        uint64        `json:"samples"`
	DurationMs     int64         `json:"durationMs"`
}

func (s *Server) handleWinProb(w http.ResponseWriter, r *http.Request) {
	var req WinProbRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	playerCards, err := poker.ParseCards(req.PlayerCards)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	talon, err := poker.ParseCards(req.Talon)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), s.timeout)
	defer cancel()
	start := time.Now()
	res, err := s.winProb.CalcWinProbDetailed(ctx, playerCards, talon, req.NrOfPlayers)
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		writeError(w, http.StatusServiceUnavailable, fmt.Errorf("calculation timed out after %s", s.timeout))
		return
	case err != nil:
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, WinProbResponse{
		WinProbability: res.Probability,
		Win:            res.Win,
		Tie:            res.Tie,
		Method:         res.Method,
		Samples:        res.Samples,
		DurationMs:     time.Now().Sub(start).Milliseconds(),
	})
}
