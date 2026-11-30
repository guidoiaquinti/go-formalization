package strconv_test

import (
	"encoding/gob"
	"fmt"
	"internal/strconv"
	"io"
	"os"
	"testing"
)

type decimalRoundFixture struct {
	Digits     string
	Point, Cut int
	Truncated  bool
	Value      uint64
	Want       string
}

func TestGoLeanDecimalRound(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_STRCONV_DECIMAL_ROUND"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c decimalRoundFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		counts, points, backing, rise, integer, preserves := strconv.GoLeanDecimalRound(c.Digits, c.Point, c.Cut, c.Truncated, c.Value)
		var states [4]string
		for i := range states {
			states[i] = fmt.Sprintf("%d:%d:x%x", counts[i], points[i], backing[i])
		}
		got := fmt.Sprintf("%s %t %s %s %s %d", states[0], rise, states[1], states[2], states[3], integer)
		if got != c.Want || !preserves {
			t.Fatalf("case %+v: Go got %q; flags and untouched backing preserved: %t", c, got, preserves)
		}
	}
}
