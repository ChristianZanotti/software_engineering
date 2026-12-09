// Package handler stellt die HTTP-API bereit (H7): JSON rein, JSON raus.
package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"texasholdem/internal/card"
	"texasholdem/internal/eval"
	"texasholdem/internal/prob"
)

// WinProbFunc ist die Signatur von prob.CalcWinProb (austauschbar für Tests).
type WinProbFunc func(playerCards, talon []card.Card, noOfPlayers int) (float32, error)

// API bündelt die Handler.
type API struct {
	calcWinProb WinProbFunc
}

// New legt die API mit der echten Monte-Carlo-Simulation an.
func New() *API { return &API{calcWinProb: prob.CalcWinProb} }

// NewWith legt die API mit einer eigenen Wahrscheinlichkeitsfunktion an.
func NewWith(f WinProbFunc) *API { return &API{calcWinProb: f} }

// Routes liefert den Router inkl. CORS, damit das Frontend separat laufen kann.
func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/evaluate", a.evaluate)
	mux.HandleFunc("POST /api/compare", a.compare)
	mux.HandleFunc("POST /api/winprob", a.winProb)
	return cors(mux)
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// handView ist die JSON-Darstellung einer bewerteten Hand.
type handView struct {
	HandVal string   `json:"handVal"`
	Best    []string `json:"best"`
}

func bestHand(cards []card.Card, ev eval.Evaluator) (handView, *eval.Hand, error) {
	h, err := eval.BestHand(cards, ev)
	if err != nil {
		return handView{}, nil, err
	}
	return handView{HandVal: h.HandVal().String(), Best: card.Strings(h.Cards())}, h, nil
}

// POST /api/evaluate {"cards": [...]} → beste Hand, bewertet mit beiden Varianten.
func (a *API) evaluate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Cards []string `json:"cards"`
	}
	if !decode(w, r, &req) {
		return
	}
	cards, err := card.ParseList(req.Cards)
	if err != nil {
		writeError(w, err)
		return
	}
	viewB, _, err := bestHand(cards, eval.ArrayEvaluator{})
	if err != nil {
		writeError(w, err)
		return
	}
	viewA, _, _ := bestHand(cards, eval.SimpleEvaluator{})
	writeJSON(w, http.StatusOK, map[string]any{
		"handVal":  viewB.HandVal,
		"best":     viewB.Best,
		"variantA": viewA.HandVal,
		"variantB": viewB.HandVal,
	})
}

// POST /api/compare {"a": [...], "b": [...]} → Gewinner.
func (a *API) compare(w http.ResponseWriter, r *http.Request) {
	var req struct {
		A []string `json:"a"`
		B []string `json:"b"`
	}
	if !decode(w, r, &req) {
		return
	}
	ca, err := card.ParseList(req.A)
	if err != nil {
		writeError(w, err)
		return
	}
	cb, err := card.ParseList(req.B)
	if err != nil {
		writeError(w, err)
		return
	}
	va, ha, err := bestHand(ca, eval.Default())
	if err != nil {
		writeError(w, err)
		return
	}
	vb, hb, err := bestHand(cb, eval.Default())
	if err != nil {
		writeError(w, err)
		return
	}
	winner := map[int]string{1: "a", -1: "b", 0: "tie"}[ha.Compare(hb)]
	writeJSON(w, http.StatusOK, map[string]any{
		"winner": winner, "handValA": va.HandVal, "handValB": vb.HandVal, "bestA": va.Best, "bestB": vb.Best,
	})
}

// POST /api/winprob {"playerCards": [...], "talon": [...], "noOfPlayers": n} → {"winProb": 0..1}.
func (a *API) winProb(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PlayerCards []string `json:"playerCards"`
		Talon       []string `json:"talon"`
		NoOfPlayers int      `json:"noOfPlayers"`
	}
	if !decode(w, r, &req) {
		return
	}
	pc, err := card.ParseList(req.PlayerCards)
	if err != nil {
		writeError(w, err)
		return
	}
	talon, err := card.ParseList(req.Talon)
	if err != nil {
		writeError(w, err)
		return
	}
	p, err := a.calcWinProb(pc, talon, req.NoOfPlayers)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"winProb": p})
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Ungültiges JSON im Request"})
		return false
	}
	return true
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	if errors.Is(err, card.ErrValidation) {
		status = http.StatusBadRequest
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
