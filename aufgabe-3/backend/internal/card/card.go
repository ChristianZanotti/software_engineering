// Package card enthält das Kartenmodell (H1): Farbe, Wert, Karte, Deck
// und die Kurzschreibweise "AS", "TD", "7H".
package card

import (
	"errors"
	"fmt"
	"strings"
)

// ErrValidation kennzeichnet ungültige Eingaben (→ HTTP 400).
var ErrValidation = errors.New("ungültige Eingabe")

// Suit ist die Farbe einer Karte. Der Wert ist zugleich die Zeile im
// cardsCalculator (Folie 10): Club=0, Diamond=1, Heart=2, Spade=3.
type Suit int

const (
	Club Suit = iota
	Diamond
	Heart
	Spade
)

// NumSuits ist die Anzahl der Farben.
const NumSuits = 4

const suitChars = "CDHS"

// String liefert das Kürzel der Farbe ("C", "D", "H", "S").
func (s Suit) String() string { return string(suitChars[s]) }

// Rank ist der Wert einer Karte. Der Wert ist zugleich die Spalte im
// cardsCalculator (Folie 10): Two=0 … Ace=12.
type Rank int

const (
	Two Rank = iota
	Three
	Four
	Five
	Six
	Seven
	Eight
	Nine
	Ten
	Jack
	Queen
	King
	Ace
)

// NumRanks ist die Anzahl der Werte.
const NumRanks = 13

const rankChars = "23456789TJQKA"

// String liefert das Kürzel des Werts ("2" … "9", "T", "J", "Q", "K", "A").
func (r Rank) String() string { return string(rankChars[r]) }

// Card ist eine Spielkarte.
type Card struct {
	Suit Suit
	Rank Rank
}

// String liefert die Kurzschreibweise, z. B. "AS" für Ass Pik.
func (c Card) String() string { return c.Rank.String() + c.Suit.String() }

// Index liefert eine eindeutige Nummer 0..51 (z. B. für Duplikatprüfung).
func (c Card) Index() int { return int(c.Suit)*NumRanks + int(c.Rank) }

// Parse liest eine Karte in Kurzschreibweise ("AS", "td", "10H").
func Parse(s string) (Card, error) {
	t := strings.ToUpper(strings.TrimSpace(s))
	if strings.HasPrefix(t, "10") {
		t = "T" + t[2:]
	}
	if len(t) != 2 {
		return Card{}, fmt.Errorf("%w: Karte %q nicht erkannt (Beispiel: AS, TD, 7H)", ErrValidation, s)
	}
	r := strings.IndexByte(rankChars, t[0])
	su := strings.IndexByte(suitChars, t[1])
	if r < 0 || su < 0 {
		return Card{}, fmt.Errorf("%w: Karte %q nicht erkannt (Beispiel: AS, TD, 7H)", ErrValidation, s)
	}
	return Card{Suit: Suit(su), Rank: Rank(r)}, nil
}

// ParseList liest mehrere Karten und prüft, dass keine doppelt vorkommt.
func ParseList(ss []string) ([]Card, error) {
	cards := make([]Card, 0, len(ss))
	for _, s := range ss {
		c, err := Parse(s)
		if err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	if err := CheckDistinct(cards); err != nil {
		return nil, err
	}
	return cards, nil
}

// MustParseList ist ParseList für Tests und Beispiele: "AS KS QS".
func MustParseList(s string) []Card {
	cards, err := ParseList(strings.Fields(s))
	if err != nil {
		panic(err)
	}
	return cards
}

// CheckDistinct meldet einen Fehler, wenn eine Karte mehrfach vorkommt.
func CheckDistinct(cards []Card) error {
	var seen [NumSuits * NumRanks]bool
	for _, c := range cards {
		if seen[c.Index()] {
			return fmt.Errorf("%w: Karte %s kommt doppelt vor", ErrValidation, c)
		}
		seen[c.Index()] = true
	}
	return nil
}

// Deck liefert alle 52 Karten in fester Reihenfolge.
func Deck() []Card {
	d := make([]Card, 0, NumSuits*NumRanks)
	for s := Club; s <= Spade; s++ {
		for r := Two; r <= Ace; r++ {
			d = append(d, Card{Suit: s, Rank: r})
		}
	}
	return d
}

// Strings wandelt Karten in ihre Kurzschreibweise um.
func Strings(cards []Card) []string {
	out := make([]string, len(cards))
	for i, c := range cards {
		out[i] = c.String()
	}
	return out
}
