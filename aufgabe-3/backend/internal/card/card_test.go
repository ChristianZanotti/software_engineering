package card

import (
	"errors"
	"testing"
)

func TestH1_ParseAndString(t *testing.T) {
	cases := map[string]string{"AS": "AS", "td": "TD", "10H": "TH", " 7c ": "7C", "2D": "2D", "KH": "KH"}
	for in, want := range cases {
		c, err := Parse(in)
		if err != nil || c.String() != want {
			t.Errorf("Parse(%q) = %v, %v; want %s", in, c, err, want)
		}
	}
	if c, _ := Parse("QH"); c.Suit != Heart || c.Rank != Queen {
		t.Errorf("QH = %+v", c)
	}
}

func TestH1_ParseRejectsInvalid(t *testing.T) {
	for _, in := range []string{"", "A", "1S", "AX", "ASS", "11H"} {
		if _, err := Parse(in); !errors.Is(err, ErrValidation) {
			t.Errorf("Parse(%q): err = %v, want ErrValidation", in, err)
		}
	}
}

func TestH1_ParseListRejectsDuplicates(t *testing.T) {
	if _, err := ParseList([]string{"AS", "KS", "as"}); !errors.Is(err, ErrValidation) {
		t.Errorf("err = %v, want ErrValidation", err)
	}
}

func TestH1_DeckHas52DistinctCards(t *testing.T) {
	d := Deck()
	if len(d) != 52 || CheckDistinct(d) != nil {
		t.Errorf("Deck: %d Karten, distinct=%v", len(d), CheckDistinct(d))
	}
}
