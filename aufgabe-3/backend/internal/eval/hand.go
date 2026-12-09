package eval

import (
	"fmt"

	"texasholdem/internal/card"
)

// HandSize ist die Anzahl Karten einer bewerteten Hand.
const HandSize = 5

// Score ist das Ergebnis einer Bewertung als Norvig-Tupel (Folie 3):
// zuerst die Kategorie, dann die Tie-Break-Ränge in absteigender Wichtigkeit.
// Beispiel Vierling Asse mit Dame: {Poker, [Ace, Queen]}.
type Score struct {
	Val   HandVal
	Ranks [HandSize]card.Rank
	N     int // Anzahl gültiger Einträge in Ranks
}

// Compare vergleicht zwei Bewertungen: -1 (s schwächer), 0 (gleich), 1 (s stärker).
func (s Score) Compare(o Score) int {
	if s.Val != o.Val {
		return sign(int(s.Val) - int(o.Val))
	}
	for i := 0; i < s.N && i < o.N; i++ {
		if s.Ranks[i] != o.Ranks[i] {
			return sign(int(s.Ranks[i]) - int(o.Ranks[i]))
		}
	}
	return 0
}

func (s *Score) add(r card.Rank) {
	s.Ranks[s.N] = r
	s.N++
}

func sign(x int) int {
	switch {
	case x < 0:
		return -1
	case x > 0:
		return 1
	}
	return 0
}

// Evaluator bewertet genau 5 Karten. Ungültige Eingaben (≠ 5 Karten,
// doppelte Karten) ergeben NotValid.
type Evaluator interface {
	Evaluate(cards []card.Card) Score
}

// Default ist die Standard-Variante (mit 2-dim. Array, H3).
func Default() Evaluator { return ArrayEvaluator{} }

// valid prüft die gemeinsame Vorbedingung beider Varianten.
func valid(cards []card.Card) bool {
	return len(cards) == HandSize && card.CheckDistinct(cards) == nil
}

// Hand ist eine Hand aus 5 Karten (Folien 6–7). handVal ist NotValid,
// bis die Hand bewertet wurde.
type Hand struct {
	cards     []card.Card
	evaluator Evaluator
	handVal   HandVal
	score     Score
	evaluated bool
}

// NewHand legt eine Hand an, die mit der Standard-Variante bewertet wird.
func NewHand(cards []card.Card) *Hand { return NewHandWith(cards, Default()) }

// NewHandWith legt eine Hand an, die mit der angegebenen Variante bewertet wird.
func NewHandWith(cards []card.Card, ev Evaluator) *Hand {
	return &Hand{
		cards:     append([]card.Card(nil), cards...),
		evaluator: ev,
		handVal:   NotValid,
	}
}

// Cards liefert eine Kopie der Karten.
func (h *Hand) Cards() []card.Card { return append([]card.Card(nil), h.cards...) }

// HandVal berechnet (einmalig) und liefert die Kategorie der Hand.
func (h *Hand) HandVal() HandVal { return h.Score().Val }

// Score berechnet (einmalig) und liefert die vollständige Bewertung.
func (h *Hand) Score() Score {
	if !h.evaluated {
		h.score = h.evaluator.Evaluate(h.cards)
		h.handVal = h.score.Val
		h.evaluated = true
	}
	return h.score
}

// Compare vergleicht zwei Hände (H4): -1, 0 oder 1 aus Sicht von h.
func (h *Hand) Compare(o *Hand) int { return h.Score().Compare(o.Score()) }

// String liefert z. B. "AS KS QS JS TS (ROYALFLUSH)".
func (h *Hand) String() string {
	return fmt.Sprintf("%v (%s)", card.Strings(h.cards), h.HandVal())
}

// combos[n] enthält alle 5-aus-n Index-Kombinationen für n = 5..7.
var combos = func() map[int][][HandSize]int {
	m := map[int][][HandSize]int{}
	for n := HandSize; n <= 7; n++ {
		var list [][HandSize]int
		var c [HandSize]int
		var rec func(start, depth int)
		rec = func(start, depth int) {
			if depth == HandSize {
				list = append(list, c)
				return
			}
			for i := start; i < n; i++ {
				c[depth] = i
				rec(i+1, depth+1)
			}
		}
		rec(0, 0)
		m[n] = list
	}
	return m
}()

// BestScore liefert die beste Bewertung aller 5-Karten-Kombinationen aus
// 5–7 Karten, ohne Speicher zu allozieren (für calcWinProb, H6).
// buf muss mindestens 5 Plätze haben. Gibt false bei falscher Kartenzahl zurück.
func BestScore(ev Evaluator, cards []card.Card, buf []card.Card) (Score, [HandSize]int, bool) {
	list, ok := combos[len(cards)]
	if !ok {
		return Score{Val: NotValid}, [HandSize]int{}, false
	}
	best := Score{Val: NotValid}
	var bestIdx [HandSize]int
	for _, c := range list {
		for i, idx := range c {
			buf[i] = cards[idx]
		}
		s := ev.Evaluate(buf[:HandSize])
		if best.Val == NotValid || s.Compare(best) > 0 {
			best, bestIdx = s, c
		}
	}
	return best, bestIdx, true
}

// BestHand liefert die beste 5-Karten-Hand aus 5–7 Karten (H4).
func BestHand(cards []card.Card, ev Evaluator) (*Hand, error) {
	if len(cards) < HandSize || len(cards) > 7 {
		return nil, fmt.Errorf("%w: es werden 5 bis 7 Karten benötigt, nicht %d", card.ErrValidation, len(cards))
	}
	if err := card.CheckDistinct(cards); err != nil {
		return nil, err
	}
	buf := make([]card.Card, HandSize)
	_, idx, _ := BestScore(ev, cards, buf)
	best := make([]card.Card, HandSize)
	for i, j := range idx {
		best[i] = cards[j]
	}
	return NewHandWith(best, ev), nil
}
