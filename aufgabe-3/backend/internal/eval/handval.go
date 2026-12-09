// Package eval bewertet Poker-Hände nach Texas-Hold'em-Regeln (H1–H5).
//
// Es gibt zwei austauschbare Varianten (Interface Evaluator):
//   - SimpleEvaluator: Variante A, ohne 2-dim. Array (H2)
//   - ArrayEvaluator:  Variante B, mit cardsCalculator [5][14]int (H3)
package eval

// HandVal ist die Kategorie einer Hand, aufsteigend nach Wertigkeit (Folie 5).
type HandVal int

const (
	HighCard HandVal = iota
	OnePair
	TwoPairs
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	Poker
	StraightFlush
	RoyalFlush
	NotValid
)

var handValNames = [...]string{
	"HIGHCARD", "ONEPAIR", "TWOPAIRS", "THREEOFAKIND", "STRAIGHT",
	"FLUSH", "FULLHOUSE", "POKER", "STRAIGHTFLUSH", "ROYALFLUSH", "NOTVALID",
}

// String liefert den Namen wie auf Folie 5 (z. B. "FULLHOUSE").
func (v HandVal) String() string {
	if v < HighCard || v > NotValid {
		return "NOTVALID"
	}
	return handValNames[v]
}
