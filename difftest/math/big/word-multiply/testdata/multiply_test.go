package big

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanWordMultiply(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_WORD_MULTIPLY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := gob.NewDecoder(bufio.NewReader(f))
	pair := func(hi, lo Word) string { return fmt.Sprintf("%d:%d", hi, lo) }
	vector := func(low []Word, carry Word) string {
		limbs := make([]string, len(low))
		for i, w := range low {
			limbs[i] = strconv.FormatUint(uint64(w), 10)
		}
		return fmt.Sprintf("%d:%s", carry, strings.Join(limbs, ","))
	}
	for row := 0; ; row++ {
		var c struct {
			M, A uint64
			X, Y []uint64
			Tag  int
			Want string
		}
		if err := r.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned word multiply rows", row)
				return
			}
			t.Fatal(err)
		}
		const sentinel Word = 973
		l := len(c.X)
		build := func(raw []uint64) []Word {
			out := make([]Word, l+2)
			for i, v := range raw {
				out[i] = Word(v)
			}
			out[l], out[l+1] = sentinel, sentinel+1
			return out[:l]
		}
		checkSpare := func(b []Word) {
			if spare := b[l : l+2]; spare[0] != sentinel || spare[1] != sentinel+1 {
				t.Fatal("changed spare backing")
			}
		}
		m, a := Word(c.M), Word(c.A)
		hi, lo := mulWW(m, a)
		out := []string{pair(hi, lo)}
		carry := [5]Word{0, 1, ^Word(0), m, a}[c.Tag]
		hi, lo = mulAddWWW_g(m, a, carry)
		out = append(out, pair(hi, lo))
		for _, fn := range []func([]Word, []Word, Word, Word) Word{mulAddVWW, mulAddVWW_g} {
			x, z := build(c.X), build(nil)
			same := c.Tag == 1 || c.Tag == 4
			if same {
				z = x
			}
			out = append(out, vector(z, fn(z, x, m, a)))
			checkSpare(x)
			checkSpare(z)
			if !same && !slices.Equal(x, build(c.X)) {
				t.Fatal("changed disjoint input")
			}
		}
		for _, fn := range []func([]Word, []Word, []Word, Word, Word) Word{addMulVVWW, addMulVVWW_g} {
			x, y, z := build(c.X), build(c.Y), build(nil)
			if c.Tag >= 3 {
				y = x
			}
			switch c.Tag {
			case 1, 4:
				z = x
			case 2:
				z = y
			}
			out = append(out, vector(z, fn(z, x, y, m, a)))
			checkSpare(x)
			checkSpare(y)
			checkSpare(z)
			inputY := c.Y
			if c.Tag >= 3 {
				inputY = c.X
			}
			if c.Tag != 1 && c.Tag != 4 && !slices.Equal(x, build(c.X)) {
				t.Fatal("changed disjoint x")
			}
			if c.Tag != 2 && c.Tag != 4 && !slices.Equal(y, build(inputY)) {
				t.Fatal("changed disjoint y")
			}
		}
		z, y := build(c.X), build(c.Y)
		if c.Tag >= 3 {
			y = z
		}
		out = append(out, vector(z, addMulVVW(z, y, m)))
		checkSpare(z)
		checkSpare(y)
		if c.Tag < 3 && !slices.Equal(y, build(c.Y)) {
			t.Fatal("changed disjoint multiplier input")
		}
		if got := strings.Join(out, "|"); got != c.Want {
			t.Fatalf("row %d %+v: native gave %q", row, c, got)
		}
	}
}
