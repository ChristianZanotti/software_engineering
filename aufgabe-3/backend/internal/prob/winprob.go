// Package prob berechnet die Gewinnwahrscheinlichkeit einer Texas-Hold'em-Hand (H6).
package prob

import (
	"fmt"
	"math/rand/v2"
	"sync"

	"texasholdem/internal/card"
	"texasholdem/internal/eval"
)

const (
	// DefaultIterations ist die Anzahl der simulierten Spiele (H6).
	DefaultIterations = 100_000
	// MinPlayers und MaxPlayers begrenzen noOfPlayers (inkl. eigener Spieler).
	MinPlayers = 2
	MaxPlayers = 10
	// chunks: feste Anzahl paralleler Teil-Simulationen, damit das Ergebnis
	// bei gleichem Seed unabhängig von der CPU-Anzahl gleich bleibt.
	chunks = 16
)

// Simulator schätzt die Gewinnwahrscheinlichkeit per Monte-Carlo-Simulation.
type Simulator struct {
	Iterations int
	Evaluator  eval.Evaluator
}

// CalcWinProb ist die Funktion von der Tafel:
// calcWinProb(↓playerCards, ↓talon, ↓noOfPlayers) ↑ 0..1 (float).
// Sie nutzt 100 000 Durchläufe, die Standard-Variante und zufälligen Seed.
func CalcWinProb(playerCards, talon []card.Card, noOfPlayers int) (float32, error) {
	sim := Simulator{Iterations: DefaultIterations, Evaluator: eval.Default()}
	return sim.CalcWinProb(rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())), playerCards, talon, noOfPlayers)
}

// CalcWinProb simuliert mit der übergebenen Zufallsquelle (für deterministische Tests).
//
// Pro Durchlauf werden die fehlenden talon-Karten und je 2 Karten pro Gegner
// zufällig aus dem Restdeck gezogen. Sieg = 1, Unentschieden mit k Spielern
// = 1/k (Split Pot), Niederlage = 0. Ergebnis = Mittelwert über alle Durchläufe.
func (s Simulator) CalcWinProb(rng *rand.Rand, playerCards, talon []card.Card, noOfPlayers int) (float32, error) {
	if err := validate(playerCards, talon, noOfPlayers); err != nil {
		return 0, err
	}
	if s.Iterations <= 0 {
		return 0, fmt.Errorf("%w: Anzahl Durchläufe muss positiv sein", card.ErrValidation)
	}

	// Seeds vorab ziehen → Ergebnis hängt nur von rng ab, nicht von der Ausführungsreihenfolge.
	var seeds [chunks][2]uint64
	for i := range seeds {
		seeds[i] = [2]uint64{rng.Uint64(), rng.Uint64()}
	}
	var wins [chunks]float64
	var wg sync.WaitGroup
	for i := 0; i < chunks; i++ {
		n := s.Iterations / chunks
		if i < s.Iterations%chunks {
			n++
		}
		wg.Add(1)
		go func(i, n int) {
			defer wg.Done()
			r := rand.New(rand.NewPCG(seeds[i][0], seeds[i][1]))
			wins[i] = s.simulate(r, n, playerCards, talon, noOfPlayers)
		}(i, n)
	}
	wg.Wait()

	total := 0.0
	for _, w := range wins {
		total += w
	}
	return float32(total / float64(s.Iterations)), nil
}

// simulate spielt n Runden und liefert die Summe der Gewinnanteile.
func (s Simulator) simulate(rng *rand.Rand, n int, playerCards, talon []card.Card, noOfPlayers int) float64 {
	known := append(append([]card.Card(nil), playerCards...), talon...)
	var used [52]bool
	for _, c := range known {
		used[c.Index()] = true
	}
	rest := make([]card.Card, 0, 52-len(known))
	for _, c := range card.Deck() {
		if !used[c.Index()] {
			rest = append(rest, c)
		}
	}

	missing := 5 - len(talon)
	need := missing + 2*(noOfPlayers-1)
	var seven [7]card.Card // [0:2] Hole Cards, [2:7] Talon
	buf := make([]card.Card, eval.HandSize)
	sum := 0.0

	for it := 0; it < n; it++ {
		// Teilweises Fisher-Yates: die ersten `need` Karten von rest sind zufällig.
		for i := 0; i < need; i++ {
			j := i + rng.IntN(len(rest)-i)
			rest[i], rest[j] = rest[j], rest[i]
		}
		copy(seven[2:], talon)
		copy(seven[2+len(talon):], rest[:missing])

		seven[0], seven[1] = playerCards[0], playerCards[1]
		mine, _, _ := eval.BestScore(s.Evaluator, seven[:], buf)

		tied, lost := 1, false
		for o := 0; o < noOfPlayers-1; o++ {
			seven[0], seven[1] = rest[missing+2*o], rest[missing+2*o+1]
			theirs, _, _ := eval.BestScore(s.Evaluator, seven[:], buf)
			switch theirs.Compare(mine) {
			case 1:
				lost = true
			case 0:
				tied++
			}
			if lost {
				break
			}
		}
		if !lost {
			sum += 1 / float64(tied)
		}
	}
	return sum
}

func validate(playerCards, talon []card.Card, noOfPlayers int) error {
	if len(playerCards) != 2 {
		return fmt.Errorf("%w: es werden genau 2 eigene Karten benötigt, nicht %d", card.ErrValidation, len(playerCards))
	}
	switch len(talon) {
	case 0, 3, 4, 5:
	default:
		return fmt.Errorf("%w: der Talon muss 0, 3, 4 oder 5 Karten haben, nicht %d", card.ErrValidation, len(talon))
	}
	if noOfPlayers < MinPlayers || noOfPlayers > MaxPlayers {
		return fmt.Errorf("%w: Spielerzahl muss zwischen %d und %d liegen", card.ErrValidation, MinPlayers, MaxPlayers)
	}
	return card.CheckDistinct(append(append([]card.Card(nil), playerCards...), talon...))
}
