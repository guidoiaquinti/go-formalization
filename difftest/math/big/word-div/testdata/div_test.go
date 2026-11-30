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

func TestGoLeanWordDiv(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_WORD_DIV"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	parse := func(s string) nat {
		x, ok := new(Int).SetString(s, 10)
		if !ok {
			t.Fatal(s)
		}
		return x.abs
	}
	code := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	text := func(x nat) string { return (&Int{abs: x.norm()}).String() }
	for row := 0; ; row++ {
		var c struct {
			Z, X, Want              string
			Cap, Len, Nil, M, Alias int
			D, Hi, Lo               uint64
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned word division rows", row)
				return
			}
			t.Fatal(err)
		}
		var old nat
		if c.Nil == 0 {
			old = make(nat, c.Cap)
			copy(old, parse(c.Z))
		}
		beforeOld := slices.Clone(old)
		x := parse(c.X)
		beforeX := slices.Clone(x)
		if c.Alias != 0 {
			x = old[:c.M]
		}
		divisor := Word(c.D)
		divide := func() (value string) {
			defer func() {
				if fault := recover(); fault != nil {
					value = "panic:" + fault.(string)
				}
			}()
			q, r := old[:c.Len].divW(x, divisor)
			reuse := cap(q) == 0 && cap(old) == 0 || alias(q, old)
			return fmt.Sprintf("%d:%d:%d:%d:%s:%s:%d", len(q), cap(q), code(q == nil), code(reuse), text(q[:cap(q)]), text(old), r)
		}
		got := divide()
		if c.Alias == 0 && !slices.Equal(x, beforeX) || c.D == 0 && !slices.Equal(old, beforeOld) {
			t.Fatal("changed read-only storage")
		}
		if c.D != 0 {
			x = parse(c.X)
			mod := x.modW(divisor)
			rec := reciprocalWord(divisor)
			q, r := divWW(Word(c.Hi), Word(c.Lo), divisor, rec)
			want := strings.Split(c.Want, "|")
			for alias := range 2 {
				in := slices.Clone(x)
				out := make(nat, len(in))
				if alias == 1 {
					out = in
				}
				rem := divWVW(out, Word(c.Hi), in, divisor)
				if state := fmt.Sprintf("%s:%d", text(out), rem); state != want[2] || alias == 0 && !slices.Equal(in, x) {
					t.Fatalf("row %d vector alias=%d got %q", row, alias, state)
				}
			}
			got += fmt.Sprintf("|%d|%s|%d:%d|%d", mod, want[2], q, r, rec)
		}
		if got != c.Want {
			t.Fatalf("row %d %+v Go %q", row, c, got)
		}
	}
}
