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

func TestGoLeanNatShiftGrow(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_NAT_SHIFT_GROW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	parse := func(text string) nat {
		n, ok := new(Int).SetString(text, 10)
		if !ok {
			t.Fatal(text)
		}
		return n.abs
	}
	magnitude := func(words nat) string { return (&Int{abs: words.norm()}).String() }
	code := func(value bool) int {
		if value {
			return 1
		}
		return 0
	}
	for row := 0; ; row++ {
		var c struct {
			Z, X, Want                                     string
			Capacity, Length, Nil, N, Shift, I, Bit, Alias int
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned native shift and bit update rows", row)
				return
			}
			t.Fatal(err)
		}
		want := strings.Split(c.Want, "|")
		for i := range 3 {
			var store nat
			if c.Nil == 0 {
				store = make(nat, c.Capacity)
				copy(store, parse(c.Z))
			}
			before := slices.Clone(store)
			src := parse(c.X)
			if len(src) != c.N {
				t.Fatal("unnormalized fixture")
			}
			sourceBefore := slices.Clone(src)
			if c.Alias != 0 {
				src = store[:c.N]
			}
			dst := store[:c.Length]
			call := func() (output string) {
				defer func() {
					if fault := recover(); fault != nil {
						output = "panic:" + fault.(string)
					}
				}()
				var result nat
				switch i {
				case 0:
					result = dst.lsh(src, uint(c.Shift))
				case 1:
					result = dst.rsh(src, uint(c.Shift))
				case 2:
					result = dst.setBit(src, uint(c.I), uint(c.Bit))
				}
				reused := cap(result) == 0 && cap(store) == 0 || alias(result, store)
				return fmt.Sprintf("%d:%d:%d:%d:%s:%s", len(result), cap(result), code(result == nil),
					code(reused), magnitude(result[:cap(result)]), magnitude(store))
			}
			if got := call(); got != want[i] {
				t.Fatalf("row %d operation %d %+v: Go %q", row, i, c, got)
			}
			if c.Alias == 0 && !slices.Equal(src, sourceBefore) || i == 2 && c.Bit > 1 && !slices.Equal(store, before) {
				t.Fatal("changed read-only storage")
			}
		}
	}
}
