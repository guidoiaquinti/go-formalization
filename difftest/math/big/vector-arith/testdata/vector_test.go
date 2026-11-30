package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanVectorArith(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_VECTOR_ARITH"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	const sentinel = Word(0xE7)
	padded := func(s string, n int) []Word {
		x, ok := new(Int).SetString(s, 10)
		if !ok || len(x.abs) > n {
			t.Fatalf("invalid vector %s of size %d", s, n)
		}
		words := make([]Word, n+2)
		copy(words[1:n+1], x.abs)
		words[0], words[n+1] = sentinel, sentinel
		return words
	}
	for row := 0; ; row++ {
		var c struct {
			N      int
			X, Y   string
			Scalar uint64
			Want   string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned vector arithmetic rows", row)
				return
			}
			t.Fatal(err)
		}
		want := strings.Split(c.Want, "|")
		check := func(kind int, operation func(z, x, y []Word) Word, aliases int) {
			for alias := range aliases {
				x, y, z := padded(c.X, c.N), padded(c.Y, c.N), padded("0", c.N)
				origX, origY := slices.Clone(x), slices.Clone(y)
				switch alias {
				case 1:
					z = x
				case 2:
					z = y
				}
				body := z[1 : c.N+1]
				carry := operation(body, x[1:c.N+1], y[1:c.N+1])
				got := fmt.Sprintf("%s:%d", (&Int{abs: nat(body).norm()}).String(), carry)
				if got != want[kind] {
					t.Fatalf("row %d kind %d alias %d %+v got %q", row, kind, alias, c, got)
				}
				if z[0] != sentinel || z[c.N+1] != sentinel ||
					alias != 1 && !slices.Equal(x, origX) || alias != 2 && !slices.Equal(y, origY) {
					t.Fatalf("row %d kind %d alias %d modified unrelated storage", row, kind, alias)
				}
			}
		}
		check(0, addVV, 3)
		check(0, addVV_g, 3)
		check(1, subVV, 3)
		check(1, subVV_g, 3)
		for i, op := range []func([]Word, []Word, Word) Word{addVW, addVW_ref, subVW, subVW_ref} {
			check(2+i/2, func(z, x, _ []Word) Word { return op(z, x, Word(c.Scalar)) }, 2)
		}
	}
}
