package strconv_test

import (
	"encoding/gob"
	"fmt"
	"internal/strconv"
	"io"
	"os"
	"testing"
)

type decimalTextFixture struct {
	Digits              string
	Point, Start, Count int
	Negative, Truncated bool
	Want                string
}

func TestGoLeanDecimalText(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_STRCONV_DECIMAL_TEXT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if result := strconv.GoLeanDigitZero(nil, 0, 0); result != 0 {
		t.Fatalf("digitZero(nil) returned %d", result)
	}
	decoder := gob.NewDecoder(file)
	for {
		var c decimalTextFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		output, trimmed, point, preserved := strconv.GoLeanDecimalText(c.Digits, c.Point, c.Negative, c.Truncated)
		if !preserved {
			t.Fatalf("case %+v: trim changed the backing digits or flags", c)
		}
		backing := []byte(c.Digits + "\x11\xff")
		written := strconv.GoLeanDigitZero(backing, c.Start, c.Count)
		if got := fmt.Sprintf("x%x %d %d %d x%x", output, trimmed, point, written, backing); got != c.Want {
			t.Fatalf("case %+v: Go got %q", c, got)
		}
	}
}
