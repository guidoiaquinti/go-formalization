package flate

import (
	"encoding/gob"
	"math"
	"os"
	"strconv"
	"testing"
)

type estimateFixture struct {
	Log    bool
	Word   uint32
	Count  uint16
	Filled int
	Cells  []uint16
	Want   string
}

func TestGoLeanTokenEstimate(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLATE_TOKEN_ESTIMATE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []estimateFixture
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	var tokens tokens
	for i, c := range cases {
		if c.Log {
			got := math.Float32bits(mFastLog2(math.Float32frombits(c.Word)))
			if row := strconv.FormatUint(uint64(got), 10); row != c.Want {
				t.Fatalf("row %d log input %08x: Go %s, Lean %s", i, c.Word, row, c.Want)
			}
			continue
		}
		tokens.n, tokens.nFilled = c.Count, c.Filled
		copy(tokens.litHist[:], c.Cells[:256])
		copy(tokens.extraHist[:], c.Cells[256:288])
		copy(tokens.offHist[:], c.Cells[288:])
		if got := strconv.Itoa(tokens.EstimatedBits()); got != c.Want {
			t.Fatalf("row %d count %d filled %d: Go %s, Lean %s", i, c.Count, c.Filled, got, c.Want)
		}
	}
	t.Logf("%d token estimate observations agree", len(cases))
}
