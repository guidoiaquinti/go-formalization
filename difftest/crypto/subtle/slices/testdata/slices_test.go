package subtle

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

type sliceSpan struct {
	Start, Size int
}

type subtleSliceFixture struct {
	Shared, Copy bool
	Left, Right  []byte
	X, Y         sliceSpan
	Want         string
}

func copyOutcome(v int, x, y []byte) (out string) {
	defer func() {
		if issue := recover(); issue != nil {
			if issue != "subtle: slices have different lengths" {
				panic(issue)
			}
			out = "panic"
		}
	}()
	ConstantTimeCopy(v, x, y)
	return "ok"
}

func TestGoLeanSubtleSlices(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CRYPTO_SUBTLE_SLICES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c subtleSliceFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		yBacking := c.Right
		if c.Shared {
			yBacking = c.Left
		}
		x := c.Left[c.X.Start : c.X.Start+c.X.Size]
		y := yBacking[c.Y.Start : c.Y.Start+c.Y.Size]
		equal := ConstantTimeCompare(x, y)
		selector := 0
		if c.Copy {
			selector = 1
		}
		status := copyOutcome(selector, x, y)
		if got := fmt.Sprintf("%d %s x%x%x", equal, status, c.Left, c.Right); got != c.Want {
			t.Fatalf("case %+v: Go got %q", c, got)
		}
	}
}
