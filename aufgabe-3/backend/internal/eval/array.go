package eval

import (
	"bytes"

	"texasholdem/internal/card"
)

// ArrayEvaluator ist Variante B (H3): Bewertung MIT 2-dim. Array.
//
// Die Karten werden in cardsCalculator [5][14]int gezählt:
//
//	         2  3  4 … K  A | Σ        Zeile 4    = Anzahl je Rang (Spaltensummen)
//	C (0)    .  .  . … .  . | [0][13]  Spalte 13  = Anzahl je Farbe (Zeilensummen)
//	D (1)    …
//	H (2)    …
//	S (3)    …
//	Σ (4)  [4][0] … [4][12]
//
// Jede Kategorie wird dann an den Summen „abgelesen“.
type ArrayEvaluator struct{}

const (
	sumRow = 4  // Zeile mit den Spaltensummen (Anzahl je Rang)
	sumCol = 13 // Spalte mit den Zeilensummen (Anzahl je Farbe)
)

// cardsCalculator ist die Zähltabelle: Zeilen = Farben + Σ, Spalten = Ränge + Σ.
type cardsCalculator [card.NumSuits + 1][card.NumRanks + 1]int

func newCardsCalculator(cards []card.Card) cardsCalculator {
	var c cardsCalculator
	for _, k := range cards {
		c[k.Suit][k.Rank]++
		c[k.Suit][sumCol]++
		c[sumRow][k.Rank]++
		c[sumRow][sumCol]++
	}
	return c
}

// Evaluate bewertet genau 5 Karten.
func (ArrayEvaluator) Evaluate(cards []card.Card) Score {
	if !valid(cards) {
		return Score{Val: NotValid}
	}
	c := newCardsCalculator(cards)

	var s Score
	switch {
	case c.isRoyalFlush():
		s.Val = RoyalFlush
	case c.isStraightFlush():
		s.Val = StraightFlush
	case c.isPoker():
		s.Val = Poker
	case c.isFullHouse():
		s.Val = FullHouse
	case c.isFlush():
		s.Val = Flush
	case c.isStraight():
		s.Val = Straight
	case c.isThreeOfAKind():
		s.Val = ThreeOfAKind
	case c.isTwoPairs():
		s.Val = TwoPairs
	case c.isOnePair():
		s.Val = OnePair
	default:
		s.Val = HighCard
	}

	// Tie-Break-Ränge aus der Σ-Zeile: erst nach Anzahl (4 … 1), dann nach Rang (A … 2).
	if top, ok := c.straightTop(); ok {
		s.add(top)
		return s
	}
	for count := 4; count >= 1; count-- {
		for col := card.NumRanks - 1; col >= 0; col-- {
			if c[sumRow][col] == count {
				s.add(card.Rank(col))
			}
		}
	}
	return s
}

// countOfRankSums zählt, wie viele Ränge genau n-mal vorkommen.
func (c *cardsCalculator) countOfRankSums(n int) int {
	k := 0
	for col := 0; col < card.NumRanks; col++ {
		if c[sumRow][col] == n {
			k++
		}
	}
	return k
}

// isPoker: eine Spaltensumme ist 4.
func (c *cardsCalculator) isPoker() bool {
	for col := 0; col < card.NumRanks; col++ {
		if c[sumRow][col] == 4 {
			return true
		}
	}
	return false
}

// isFlush: eine Zeilensumme ist 5.
func (c *cardsCalculator) isFlush() bool {
	for row := 0; row < card.NumSuits; row++ {
		if c[row][sumCol] == 5 {
			return true
		}
	}
	return false
}

// sumOfColsStr ist die Σ-Zeile als String, mit der Anzahl der Asse als
// erste und letzte Ziffer (damit das Ass auch als 1 zählt), z. B. "0" + "1111100000000".
func (c *cardsCalculator) sumOfColsStr() []byte {
	var b [card.NumRanks + 1]byte
	b[0] = byte('0' + c[sumRow][card.Ace])
	for col := 0; col < card.NumRanks; col++ {
		b[col+1] = byte('0' + c[sumRow][col])
	}
	return b[:]
}

var fiveInARow = []byte("11111")

// straightTop liefert die höchste Karte einer Straße (Wheel A-2-3-4-5 → Five).
func (c *cardsCalculator) straightTop() (card.Rank, bool) {
	i := bytes.LastIndex(c.sumOfColsStr(), fiveInARow)
	if i < 0 {
		return 0, false
	}
	// Position i im String entspricht Spalte i-1; die Straße endet 4 Spalten weiter.
	return card.Rank(i + 3), true
}

// isStraight: die Σ-Zeile enthält "11111".
func (c *cardsCalculator) isStraight() bool {
	_, ok := c.straightTop()
	return ok
}

func (c *cardsCalculator) isStraightFlush() bool { return c.isStraight() && c.isFlush() }

func (c *cardsCalculator) isRoyalFlush() bool {
	top, ok := c.straightTop()
	return ok && top == card.Ace && c.isFlush()
}

func (c *cardsCalculator) isFullHouse() bool {
	return c.countOfRankSums(3) == 1 && c.countOfRankSums(2) == 1
}

func (c *cardsCalculator) isThreeOfAKind() bool {
	return c.countOfRankSums(3) == 1 && c.countOfRankSums(2) == 0
}

func (c *cardsCalculator) isTwoPairs() bool { return c.countOfRankSums(2) == 2 }

func (c *cardsCalculator) isOnePair() bool {
	return c.countOfRankSums(2) == 1 && c.countOfRankSums(3) == 0
}
