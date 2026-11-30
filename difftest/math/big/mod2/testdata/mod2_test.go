package big

import (
	"bufio"
	"encoding/gob"
	"errors"
	"io"
	"os"
	"slices"
	"testing"
)

func TestGoLeanMod2(t *testing.T) {
	t.Run("SharedInputWitness", func(t *testing.T) {
		// Reducing the first alias changes the word seen through the second
		// alias, whose slice length still includes the now-zero high word.
		shared := nat{2}
		got := shared.subMod2N(shared, shared, 1)
		if !slices.Equal(got, nat{2}) {
			t.Fatalf("pinned shared-input result = %v, want [2]", got)
		}
	})
	f, err := os.Open(os.Getenv("GOLEAN_BIG_MOD2"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	parse := func(s string) nat {
		x, ok := new(Int).SetString(s, 10)
		if !ok || x.neg {
			t.Fatalf("invalid natural %q", s)
		}
		return x.abs
	}
	verify := func(got nat, want string, row, alias int, op string) {
		if len(got) > 0 && got[len(got)-1] == 0 {
			t.Fatalf("row %d alias %d %s: noncanonical length %d", row, alias, op, len(got))
		}
		value := (&Int{abs: got}).String()
		if value != want {
			t.Fatalf("row %d alias %d %s: got %s want %s", row, alias, op, value, want)
		}
	}
	for row := 0; ; row++ {
		var c struct {
			N                         uint
			X, Y, Trunc, Diff, Shared string
		}
		err := dec.Decode(&c)
		if errors.Is(err, io.EOF) && row > 0 {
			t.Logf("%d pinned natural modulo rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		x, y := parse(c.X), parse(c.Y)
		beforeX, beforeY := slices.Clone(x), slices.Clone(y)
		verify(nat(nil).trunc(x, c.N), c.Trunc, row, 0, "trunc")
		verify(nat(nil).subMod2N(x, y, c.N), c.Diff, row, 0, "subMod2N")
		if !slices.Equal(x, beforeX) || !slices.Equal(y, beforeY) {
			t.Fatalf("row %d: disjoint call modified an input", row)
		}
		copyX := slices.Clone(x)
		verify(copyX.trunc(copyX, c.N), c.Trunc, row, 1, "trunc")
		copyX = slices.Clone(x)
		verify(copyX.subMod2N(copyX, y, c.N), c.Diff, row, 1, "subMod2N")
		if !slices.Equal(y, beforeY) {
			t.Fatalf("row %d: receiver aliasing x modified y", row)
		}
		copyY := slices.Clone(y)
		verify(copyY.subMod2N(x, copyY, c.N), c.Diff, row, 2, "subMod2N")
		if !slices.Equal(x, beforeX) {
			t.Fatalf("row %d: receiver aliasing y modified x", row)
		}
		verify(x.subMod2N(x, x, c.N), c.Shared, row, 3, "subMod2N")
	}
}
