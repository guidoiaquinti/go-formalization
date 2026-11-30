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

func TestGoLeanNatAddSub(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_NAT_ADD_SUB"))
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
	code := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	for row := 0; ; row++ {
		var c struct {
			Z, X, Y, Want                      string
			Capacity, Length, Nil, M, N, Alias int
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned natural add/sub rows", row)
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
			z := store[:c.Length]
			x, y := parse(c.X), parse(c.Y)
			xBefore, yBefore := slices.Clone(x), slices.Clone(y)
			if c.Alias == 1 {
				x = store[:c.M]
			} else if c.Alias == 2 {
				y = store[:c.N]
			}
			call := func() (out string) {
				defer func() {
					if fault := recover(); fault != nil {
						out = "panic:" + fault.(string) + ":" + magnitude(store)
					}
				}()
				var result nat
				switch i {
				case 0:
					result = z.add(x, y)
				case 1:
					result = z.sub(x, y)
				case 2:
					addTo(z, x[:min(len(x), len(z))])
					result = z
				}
				reused := cap(result) == 0 && cap(store) == 0 || alias(result, store)
				return fmt.Sprintf("%d:%d:%d:%d:%s:%s", len(result), cap(result), code(result == nil),
					code(reused), magnitude(result[:cap(result)]), magnitude(store))
			}
			if got := call(); got != want[i] || c.Alias != 1 && !slices.Equal(x, xBefore) || c.Alias != 2 && !slices.Equal(y, yBefore) {
				t.Fatalf("row %d operation %d %+v: Go %q or changed input", row, i, c, got)
			}
		}
	}
}
