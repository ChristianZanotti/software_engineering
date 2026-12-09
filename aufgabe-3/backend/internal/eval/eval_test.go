package eval

import (
	"testing"

	"texasholdem/internal/card"
)

var variants = map[string]Evaluator{
	"A_ohne2D": SimpleEvaluator{},
	"B_mit2D":  ArrayEvaluator{},
}

func TestH1_HandValNamesAsOnSlide(t *testing.T) {
	want := []string{"HIGHCARD", "ONEPAIR", "TWOPAIRS", "THREEOFAKIND", "STRAIGHT",
		"FLUSH", "FULLHOUSE", "POKER", "STRAIGHTFLUSH", "ROYALFLUSH", "NOTVALID"}
	for i, w := range want {
		if got := HandVal(i).String(); got != w {
			t.Errorf("HandVal(%d) = %s, want %s", i, got, w)
		}
	}
}

func TestH1_NewHandStartsNotValid(t *testing.T) {
	h := NewHand(card.MustParseList("AS KS QS JS TS"))
	if h.handVal != NotValid {
		t.Fatalf("handVal vor Bewertung = %s, want NOTVALID", h.handVal)
	}
	if h.HandVal() != RoyalFlush || h.handVal != RoyalFlush {
		t.Fatalf("handVal nach Bewertung = %s, want ROYALFLUSH", h.handVal)
	}
}

func TestH1_InvalidHands(t *testing.T) {
	cases := map[string][]card.Card{
		"4 Karten": card.MustParseList("AS KS QS JS"),
		"6 Karten": card.MustParseList("AS KS QS JS TS 9S"),
		"doppelt":  {{Suit: card.Spade, Rank: card.Ace}, {Suit: card.Spade, Rank: card.Ace}, {Suit: card.Heart, Rank: card.Two}, {Suit: card.Heart, Rank: card.Three}, {Suit: card.Heart, Rank: card.Four}},
		"leer":     nil,
	}
	for vname, ev := range variants {
		for name, cards := range cases {
			if got := NewHandWith(cards, ev).HandVal(); got != NotValid {
				t.Errorf("%s/%s: got %s, want NOTVALID", vname, name, got)
			}
		}
	}
}

func TestH3_SlideExamples(t *testing.T) {
	cases := []struct {
		cards string
		want  HandVal
	}{
		{"6S 6C TC TD KD", TwoPairs},      // Folie 7, 9, 12
		{"KC KH KS TC TS", FullHouse},     // Folie 11
		{"8C 8D 8H 8S QC", Poker},         // Folie 13
		{"QC 8C 6C 4C 3C", Flush},         // Folie 15
		{"2D 3C 4S 5D 6C", Straight},      // Folie 17
		{"5C 6C 7C 8C 9C", StraightFlush}, // Folie 19
		{"TC JC QC KC AC", RoyalFlush},    // Folie 4
		{"AH 2C 3D 4S 5H", Straight},      // Ass als 1 (Wheel)
		{"AC 2C 3C 4C 5C", StraightFlush}, // Steel Wheel ist kein Royal Flush
		{"QH KC AD 2S 3H", HighCard},      // kein Straight „um die Ecke“
		{"QD QH QS 7C 2D", ThreeOfAKind},  // Folie 4
		{"JC JS 9H 4D 2C", OnePair},       // Folie 4
		{"AH KD 9C 7S 3H", HighCard},      // Folie 4
		{"6H 8H QH KH AH", Flush},         // Folie 4
		{"9H TH JH QH KH", StraightFlush}, // höchster Straight Flush unter Royal
		{"7H 8H 9S TD JC", Straight},      // Folie 4
	}
	for vname, ev := range variants {
		for _, tc := range cases {
			if got := NewHandWith(card.MustParseList(tc.cards), ev).HandVal(); got != tc.want {
				t.Errorf("%s: %s = %s, want %s", vname, tc.cards, got, tc.want)
			}
		}
	}
}

func TestH4_Compare(t *testing.T) {
	cases := []struct {
		name string
		a, b string
		want int
	}{
		{"Paar Asse > Paar Könige", "AS AH 7C 5D 2S", "KS KH QC JD 9S", 1},
		{"gleiches Paar, höherer Kicker", "AS AH KC 5D 2S", "AD AC QC JD 9S", 1},
		{"Zwei Paare: höheres Paar zählt", "KS KH 2C 2D 3S", "QS QH JC JD AS", 1},
		{"Poker: Kicker entscheidet (Norvig)", "AS AH AD AC QH", "AS AH AD AC JH", 1},
		{"Wheel < 6-high Straight", "AH 2C 3D 4S 5H", "2D 3C 4S 5D 6C", -1},
		{"Full House: Drilling zählt zuerst", "2S 2H 2D AC AS", "KS KH QD QC QS", -1},
		{"Flush: höchste Karte", "AH 9H 7H 5H 3H", "KC QC JC 9C 7C", 1},
		{"Flush schlägt Straight", "QC 8C 6C 4C 3C", "TD JS QH KC AD", 1},
		{"gleiche Wertigkeit, andere Farben", "AS KS 9D 7C 3H", "AH KH 9C 7D 3S", 0},
		{"High Card: letzter Kicker", "AS KS 9D 7C 3H", "AH KH 9C 7D 2S", 1},
	}
	for vname, ev := range variants {
		for _, tc := range cases {
			a := NewHandWith(card.MustParseList(tc.a), ev)
			b := NewHandWith(card.MustParseList(tc.b), ev)
			if got := a.Compare(b); got != tc.want {
				t.Errorf("%s/%s: Compare = %d, want %d", vname, tc.name, got, tc.want)
			}
			if got := b.Compare(a); got != -tc.want {
				t.Errorf("%s/%s: umgekehrt = %d, want %d", vname, tc.name, got, -tc.want)
			}
		}
	}
}

func TestH4_BestHandOfSeven(t *testing.T) {
	cases := []struct {
		cards string
		want  HandVal
		best  string
	}{
		// playerCards AS KS + talon QS JS TS 2H 3D → Royal Flush
		{"AS KS QS JS TS 2H 3D", RoyalFlush, "AS KS QS JS TS"},
		// Straight und Flush, aber nicht dieselben Karten → nur Flush
		{"2H 3H 4C 5D 6H 9H KH", Flush, "2H 3H 6H 9H KH"},
		// zwei Drillinge → Full House mit dem höheren Drilling
		{"9S 9H 9D 4C 4S 4H AD", FullHouse, ""},
		// drei Paare → die zwei höchsten + bester Kicker
		{"KS KH 8D 8C 3S 3H 2D", TwoPairs, ""},
		// 6 Karten (Turn)
		{"AH 2C 3D 4S 5H 6D", Straight, ""},
	}
	for vname, ev := range variants {
		for _, tc := range cases {
			h, err := BestHand(card.MustParseList(tc.cards), ev)
			if err != nil {
				t.Fatal(err)
			}
			if h.HandVal() != tc.want {
				t.Errorf("%s: best(%s) = %s, want %s", vname, tc.cards, h, tc.want)
			}
		}
	}
	// Full House mit höherem Drilling: 999 44 schlägt 444 99
	h, _ := BestHand(card.MustParseList("9S 9H 9D 4C 4S 4H AD"), Default())
	if want := NewHand(card.MustParseList("9S 9H 9D 4C 4S")); h.Compare(want) != 0 {
		t.Errorf("best = %s, want 9-9-9-4-4", h)
	}
	// Drei Paare: KK 88 mit Kicker 3
	h, _ = BestHand(card.MustParseList("KS KH 8D 8C 3S 3H 2D"), Default())
	if want := NewHand(card.MustParseList("KS KH 8D 8C 3S")); h.Compare(want) != 0 {
		t.Errorf("best = %s, want K-K-8-8-3", h)
	}
	// Turn: 6-high Straight statt Wheel
	h, _ = BestHand(card.MustParseList("AH 2C 3D 4S 5H 6D"), Default())
	if want := NewHand(card.MustParseList("2C 3D 4S 5H 6D")); h.Compare(want) != 0 {
		t.Errorf("best = %s, want 2-6 Straight", h)
	}
}

func TestH4_BestHandRejectsWrongCount(t *testing.T) {
	for _, s := range []string{"AS KS QS JS", "AS KS QS JS TS 9S 8S 7S"} {
		if _, err := BestHand(card.MustParseList(s), Default()); err == nil {
			t.Errorf("BestHand(%s): Fehler erwartet", s)
		}
	}
}

// forAllHands ruft f für jede der 2 598 960 5-Karten-Hände auf.
func forAllHands(f func(cards []card.Card)) {
	deck := card.Deck()
	hand := make([]card.Card, HandSize)
	for a := 0; a < 52; a++ {
		hand[0] = deck[a]
		for b := a + 1; b < 52; b++ {
			hand[1] = deck[b]
			for c := b + 1; c < 52; c++ {
				hand[2] = deck[c]
				for d := c + 1; d < 52; d++ {
					hand[3] = deck[d]
					for e := d + 1; e < 52; e++ {
						hand[4] = deck[e]
						f(hand)
					}
				}
			}
		}
	}
}

func TestH5_AllHandsBothVariantsAgree(t *testing.T) {
	if testing.Short() {
		t.Skip("vollständige Aufzählung im -short-Modus übersprungen")
	}
	want := map[HandVal]int{
		RoyalFlush: 4, StraightFlush: 36, Poker: 624, FullHouse: 3744, Flush: 5108,
		Straight: 10200, ThreeOfAKind: 54912, TwoPairs: 123552, OnePair: 1098240, HighCard: 1302540,
	}
	ea, eb := SimpleEvaluator{}, ArrayEvaluator{}
	counts := map[HandVal]int{}
	total, mismatches := 0, 0
	forAllHands(func(cards []card.Card) {
		sa := ea.Evaluate(cards)
		sb := eb.Evaluate(cards)
		if sa != sb {
			if mismatches < 5 {
				t.Errorf("Varianten uneinig bei %v: A=%v B=%v", card.Strings(cards), sa, sb)
			}
			mismatches++
		}
		counts[sb.Val]++
		total++
	})
	if total != 2598960 {
		t.Errorf("Anzahl Hände = %d, want 2598960", total)
	}
	if mismatches > 0 {
		t.Errorf("%d Hände unterschiedlich bewertet", mismatches)
	}
	for v, n := range want {
		if counts[v] != n {
			t.Errorf("%s: %d, want %d", v, counts[v], n)
		}
	}
}

func benchmarkAllHands(b *testing.B, ev Evaluator) {
	for i := 0; i < b.N; i++ {
		forAllHands(func(cards []card.Card) { ev.Evaluate(cards) })
	}
}

// BenchmarkH5_VariantA misst Variante A über alle 2 598 960 Hände.
func BenchmarkH5_VariantA(b *testing.B) { benchmarkAllHands(b, SimpleEvaluator{}) }

// BenchmarkH5_VariantB misst Variante B über alle 2 598 960 Hände.
func BenchmarkH5_VariantB(b *testing.B) { benchmarkAllHands(b, ArrayEvaluator{}) }
