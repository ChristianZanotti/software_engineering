package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"texasholdem/internal/card"
)

func do(t *testing.T, api *API, method, path, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	api.Routes().ServeHTTP(rec, req)
	var out map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("keine JSON-Antwort: %q", rec.Body.String())
		}
	}
	return rec.Code, out
}

func fixedProb(p float32) WinProbFunc {
	return func(_, _ []card.Card, _ int) (float32, error) { return p, nil }
}

func TestH7_EvaluateSevenCards(t *testing.T) {
	code, out := do(t, New(), "POST", "/api/evaluate", `{"cards":["AS","KS","QS","JS","TS","2H","3D"]}`)
	if code != 200 {
		t.Fatalf("status %d: %v", code, out)
	}
	for _, k := range []string{"handVal", "variantA", "variantB"} {
		if out[k] != "ROYALFLUSH" {
			t.Errorf("%s = %v, want ROYALFLUSH", k, out[k])
		}
	}
	if best := out["best"].([]any); len(best) != 5 {
		t.Errorf("best = %v, want 5 Karten", best)
	}
}

func TestH7_Compare(t *testing.T) {
	code, out := do(t, New(), "POST", "/api/compare", `{"a":["AS","AH","7C","5D","2S"],"b":["KS","KH","QC","JD","9S"]}`)
	if code != 200 || out["winner"] != "a" || out["handValA"] != "ONEPAIR" {
		t.Errorf("status %d, %v", code, out)
	}
	_, out = do(t, New(), "POST", "/api/compare", `{"a":["AS","KS","9D","7C","3H"],"b":["AH","KH","9C","7D","3S"]}`)
	if out["winner"] != "tie" {
		t.Errorf("winner = %v, want tie", out["winner"])
	}
}

func TestH7_WinProb(t *testing.T) {
	code, out := do(t, NewWith(fixedProb(0.25)), "POST", "/api/winprob", `{"playerCards":["AS","AH"],"talon":[],"noOfPlayers":4}`)
	if code != 200 || out["winProb"] != 0.25 {
		t.Errorf("status %d, %v", code, out)
	}
}

func TestH7_WinProbRealSimulationValidates(t *testing.T) {
	code, out := do(t, New(), "POST", "/api/winprob", `{"playerCards":["AS","AH"],"talon":["2C"],"noOfPlayers":2}`)
	if code != 400 || !strings.Contains(out["error"].(string), "Talon") {
		t.Errorf("status %d, %v", code, out)
	}
}

func TestH7_BadInputIs400(t *testing.T) {
	cases := []struct{ path, body string }{
		{"/api/evaluate", `kein json`},
		{"/api/evaluate", `{"cards":["AS","KS","QS","JS"]}`},
		{"/api/evaluate", `{"cards":["AS","AS","QS","JS","TS"]}`},
		{"/api/evaluate", `{"cards":["XX","KS","QS","JS","TS"]}`},
		{"/api/compare", `{"a":["AS"],"b":["KS","KH","QC","JD","9S"]}`},
		{"/api/winprob", `{"playerCards":["AS"],"talon":[],"noOfPlayers":2}`},
		{"/api/winprob", `{"playerCards":["AS","AH"],"talon":[],"noOfPlayers":11}`},
	}
	for _, tc := range cases {
		code, out := do(t, New(), "POST", tc.path, tc.body)
		if code != 400 || out["error"] == "" {
			t.Errorf("%s %s: status %d, %v", tc.path, tc.body, code, out)
		}
	}
}

func TestH7_CORSPreflight(t *testing.T) {
	req := httptest.NewRequest("OPTIONS", "/api/winprob", nil)
	rec := httptest.NewRecorder()
	New().Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("status %d, headers %v", rec.Code, rec.Header())
	}
}
