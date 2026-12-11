package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"texasholdem/internal/equity"
	"texasholdem/internal/poker"
)

const maxBodyBytes = 64 << 10

// Server bündelt die HTTP-Handler der API. Abhängigkeiten werden injiziert.
type Server struct {
	engine    *equity.Engine
	evaluator *poker.Evaluator
	timeout   time.Duration
	logger    *slog.Logger
	mux       *http.ServeMux
}

// NewServer erzeugt einen Server. timeout begrenzt die Rechenzeit pro Anfrage.
func NewServer(engine *equity.Engine, evaluator *poker.Evaluator, timeout time.Duration, logger *slog.Logger) *Server {
	s := &Server{engine: engine, evaluator: evaluator, timeout: timeout, logger: logger, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/v1/health", s.handleHealth)
	s.mux.HandleFunc("POST /api/v1/equity", s.handleEquity)
	s.mux.HandleFunc("POST /api/v1/evaluate", s.handleEvaluate)
}

// Handler liefert den vollständigen HTTP-Handler inkl. Middleware.
func (s *Server) Handler() http.Handler {
	return recoverer(s.logger, logging(s.logger, cors(s.mux)))
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleEquity(w http.ResponseWriter, r *http.Request) {
	var req EquityRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	scenario, err := req.toScenario()
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	method, err := equity.ParseMethod(req.Method)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	calc, err := s.engine.Calculator(method, req.Iterations)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), s.timeout)
	defer cancel()
	result, err := calc.Calculate(ctx, scenario)
	switch {
	case errors.Is(err, equity.ErrTooManyOutcomes):
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	case errors.Is(err, context.DeadlineExceeded):
		writeError(w, http.StatusServiceUnavailable, fmt.Errorf("calculation timed out after %s", s.timeout))
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, newEquityResponse(result))
}

func (s *Server) handleEvaluate(w http.ResponseWriter, r *http.Request) {
	var req EvaluateRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	cards, err := poker.ParseCards(req.Cards)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	best, value, err := s.evaluator.BestHand(cards)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, EvaluateResponse{Category: value.Category(), Value: value, BestFive: best})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, ErrorResponse{Error: err.Error()})
}
