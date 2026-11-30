package big

import (
	"bufio"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"slices"
	"testing"
)

type scratchRandomSource struct {
	script []uint32
	used   int
}

func (*scratchRandomSource) Seed(int64) {}
func (s *scratchRandomSource) Int63() int64 {
	if s.used == len(s.script) {
		panic("script exhausted")
	}
	value := s.script[s.used]
	s.used++
	return int64(value) << 31
}

func TestGoLeanNatRandom(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_NAT_RANDOM"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(bufio.NewReader(file))
	for row := 0; ; row++ {
		var c struct {
			Limit string
			Draws []uint32
			Want  string
		}
		err := dec.Decode(&c)
		if errors.Is(err, io.EOF) && row > 0 {
			t.Logf("%d pinned random rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		limit, ok := new(Int).SetString(c.Limit, 10)
		if !ok {
			t.Fatalf("invalid limit %q", c.Limit)
		}
		natReceipt := "-"
		if limit.Sign() > 0 {
			old := slices.Clone(limit.abs)
			source := &scratchRandomSource{script: c.Draws}
			got := limit.abs.random(rand.New(source), limit.abs, limit.abs.bitLen())
			if alias(got, limit.abs) || !slices.Equal(limit.abs, old) ||
				len(got) > 0 && got[len(got)-1] == 0 {
				t.Fatalf("row %d: natural result has invalid storage", row)
			}
			natReceipt = fmt.Sprintf("%s:%d", (&Int{abs: got}).String(), source.used)
		}
		for overlap := range 2 {
			in := new(Int).Set(limit)
			dest := NewInt(-123)
			if overlap == 1 {
				dest = in
			}
			source := &scratchRandomSource{script: c.Draws}
			got := dest.Rand(rand.New(source), in)
			if got != dest || got.neg || limit.Sign() <= 0 && got.abs != nil ||
				overlap == 0 && in.Cmp(limit) != 0 || len(got.abs) > 0 && got.abs[len(got.abs)-1] == 0 {
				t.Fatalf("row %d: unexpected signed result or operand mutation", row)
			}
			receipt := fmt.Sprintf("%s|%s:%d", natReceipt, got.String(), source.used)
			if receipt != c.Want {
				t.Fatalf("row %d receiver mode %d: got %q want %q", row, overlap, receipt, c.Want)
			}
		}
	}
}
