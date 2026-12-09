package prob

import (
	"errors"
	"math"
	"math/rand/v2"
	"strings"
	"testing"

	"texasholdem/internal/card"
	"texasholdem/internal/eval"
)

func calc(t *testing.T, player, talon string, players int) float32 {
	t.Helper()
	sim := Simulator{Iterations: DefaultIterations, Evaluator: eval.Default()}
	p, err := sim.CalcWinProb(rand.New(rand.NewPCG(1, 2)), card.MustParseList(player), card.MustParseList(talon), players)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func near(t *testing.T, name string, got float32, want, tol float64) {
	t.Helper()
	if math.Abs(float64(got)-want) > tol {
		t.Errorf("%s: %.4f, want %.3f ± %.3f", name, got, want, tol)
	}
}

func TestH6_PocketAcesHeadsUp(t *testing.T) {
	near(t, "AA vs 1", calc(t, "AS AH", "", 2), 0.85, 0.01)
}

func TestH6_SevenTwoOffsuitHeadsUp(t *testing.T) {
	near(t, "72o vs 1", calc(t, "7C 2D", "", 2), 0.35, 0.01)
}

func TestH6_RoyalFlushOnBoardIsSplitByAll(t *testing.T) {
	for n := MinPlayers; n <= MaxPlayers; n++ {
		near(t, "Royal Flush im Talon", calc(t, "2C 3D", "AS KS QS JS TS", n), 1/float64(n), 1e-6)
	}
}

func TestH6_OwnRoyalFlushAlwaysWins(t *testing.T) {
	near(t, "eigener Royal Flush", calc(t, "AH KH", "QH JH TH 2C 3D", 6), 1, 0)
}

func TestH6_MoreOpponentsLowerProbability(t *testing.T) {
	p2, p6 := calc(t, "AS AH", "", 2), calc(t, "AS AH", "", 6)
	if !(p2 > p6) {
		t.Errorf("AA: 2 Spieler %.3f sollte > 6 Spieler %.3f sein", p2, p6)
	}
}

func TestH6_ResultInRange(t *testing.T) {
	cases := []struct{ player, talon string }{
		{"AS AH", ""}, {"7C 2D", "AH KD QS"}, {"9C 9D", "2H 3H 4H 5H"}, {"KC QC", "2D 7S JH 4C 8D"},
	}
	for _, tc := range cases {
		for _, n := range []int{MinPlayers, 5, MaxPlayers} {
			if p := calc(t, tc.player, tc.talon, n); p < 0 || p > 1 {
				t.Errorf("%s | %s | %d: %f außerhalb [0,1]", tc.player, tc.talon, n, p)
			}
		}
	}
}

func TestH6_DeterministicWithSeed(t *testing.T) {
	if a, b := calc(t, "JS TS", "9S 2D 3C", 4), calc(t, "JS TS", "9S 2D 3C", 4); a != b {
		t.Errorf("gleicher Seed, verschiedene Ergebnisse: %f / %f", a, b)
	}
}

func TestH6_Validation(t *testing.T) {
	cases := []struct {
		name          string
		player, talon string
		players       int
	}{
		{"1 eigene Karte", "AS", "", 2},
		{"3 eigene Karten", "AS AH AD", "", 2},
		{"Talon mit 1 Karte", "AS AH", "2C", 2},
		{"Talon mit 6 Karten", "AS AH", "2C 3C 4C 5C 6C 7C", 2},
		{"1 Spieler", "AS AH", "", 1},
		{"11 Spieler", "AS AH", "", 11},
		{"doppelte Karte", "AS AH", "AS 2C 3C", 2},
	}
	for _, tc := range cases {
		player, _ := card.ParseList(strings.Fields(tc.player))
		talon, _ := card.ParseList(strings.Fields(tc.talon))
		_, err := CalcWinProb(player, talon, tc.players)
		if !errors.Is(err, card.ErrValidation) {
			t.Errorf("%s: err = %v, want ErrValidation", tc.name, err)
		}
	}
}

func BenchmarkH6_CalcWinProb6Players(b *testing.B) {
	p, tl := card.MustParseList("AS KS"), card.MustParseList("")
	for i := 0; i < b.N; i++ {
		_, _ = CalcWinProb(p, tl, 6)
	}
}
