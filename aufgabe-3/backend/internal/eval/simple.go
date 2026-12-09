package eval

import "texasholdem/internal/card"

// SimpleEvaluator ist Variante A (H2): Bewertung OHNE 2-dim. Array.
//
// Idee (Peter Norvig): Ränge absteigend sortieren und in Gruppen gleicher
// Ränge zusammenfassen, sortiert nach (Anzahl, Rang). Das Muster der
// Gruppengrößen bestimmt die Kategorie, z. B. 4-1 = Poker, 3-2 = Full House.
type SimpleEvaluator struct{}

type group struct {
	rank  card.Rank
	count int
}

// Evaluate bewertet genau 5 Karten.
func (SimpleEvaluator) Evaluate(cards []card.Card) Score {
	if !valid(cards) {
		return Score{Val: NotValid}
	}

	// 1. Ränge absteigend sortieren (Insertion Sort, 5 Elemente).
	var ranks [HandSize]card.Rank
	for i, c := range cards {
		ranks[i] = c.Rank
	}
	for i := 1; i < HandSize; i++ {
		for j := i; j > 0 && ranks[j] > ranks[j-1]; j-- {
			ranks[j], ranks[j-1] = ranks[j-1], ranks[j]
		}
	}

	// 2. Gruppen gleicher Ränge bilden, nach (Anzahl, Rang) absteigend sortieren.
	var groups [HandSize]group
	n := 0
	for i, r := range ranks {
		if i > 0 && r == ranks[i-1] {
			groups[n-1].count++
		} else {
			groups[n] = group{rank: r, count: 1}
			n++
		}
	}
	for i := 1; i < n; i++ {
		for j := i; j > 0 && groups[j].count > groups[j-1].count; j-- {
			groups[j], groups[j-1] = groups[j-1], groups[j]
		}
	}

	// 3. Flush: alle Karten haben die Farbe der ersten.
	flush := true
	for _, c := range cards[1:] {
		if c.Suit != cards[0].Suit {
			flush = false
		}
	}

	// 4. Straight: 5 verschiedene Ränge mit Abstand 4, oder A-5-4-3-2 (Wheel).
	straightTop, straight := card.Rank(0), false
	if n == HandSize {
		if ranks[0]-ranks[4] == 4 {
			straightTop, straight = ranks[0], true
		} else if ranks[0] == card.Ace && ranks[1] == card.Five {
			straightTop, straight = card.Five, true
		}
	}

	var s Score
	switch {
	case straight && flush && straightTop == card.Ace:
		s.Val = RoyalFlush
	case straight && flush:
		s.Val = StraightFlush
	case groups[0].count == 4:
		s.Val = Poker
	case groups[0].count == 3 && groups[1].count == 2:
		s.Val = FullHouse
	case flush:
		s.Val = Flush
	case straight:
		s.Val = Straight
	case groups[0].count == 3:
		s.Val = ThreeOfAKind
	case groups[0].count == 2 && groups[1].count == 2:
		s.Val = TwoPairs
	case groups[0].count == 2:
		s.Val = OnePair
	default:
		s.Val = HighCard
	}

	if straight {
		s.add(straightTop)
		return s
	}
	for _, g := range groups[:n] {
		s.add(g.rank)
	}
	return s
}
