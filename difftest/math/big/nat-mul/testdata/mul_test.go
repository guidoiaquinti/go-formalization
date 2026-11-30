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

func TestGoLeanNatMul(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_NAT_MUL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	parse := func(text string) nat {
		v, ok := new(Int).SetString(text, 10)
		if !ok {
			t.Fatal(text)
		}
		return v.abs
	}
	text := func(v nat) string { return (&Int{abs: v.norm()}).String() }
	code := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	stk := getStack()
	defer stk.free()
	for row := 0; ; row++ {
		var c struct {
			Z, X, Y, Want              string
			M, N, Cap, Len, Nil, Alias int
			Scalar, Carry              uint64
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned natural multiplication rows", row)
				return
			}
			t.Fatal(err)
		}
		wants := strings.Split(c.Want, "|")
		for i := range 5 {
			var storage nat
			if c.Nil == 0 {
				storage = make(nat, c.Cap)
				copy(storage, parse(c.Z))
			}
			z := storage[:c.Len]
			x, y := parse(c.X), parse(c.Y)
			beforeX, beforeY := slices.Clone(x), slices.Clone(y)
			aliasProfile := c.Alias
			if i >= 3 {
				aliasProfile = 0
			}
			if aliasProfile == 1 {
				x = storage[:c.M]
			} else if aliasProfile == 2 {
				y = storage[:c.N]
			}
			if i >= 3 {
				if i == 4 && len(x) == 0 {
					continue
				}
				n := len(x) + len(y)
				if i == 4 {
					n = 2 * len(x)
				}
				result := make(nat, n+2)
				for j := range result {
					result[j] = 11
				}
				if i == 3 {
					basicMul(result[:n], x, y)
				} else {
					basicSqr(stk, result[:n], x)
				}
				if got := text(result[:n]); got != wants[i] || result[n] != 11 || result[n+1] != 11 ||
					!slices.Equal(x, beforeX) || !slices.Equal(y, beforeY) {
					t.Fatalf("row %d operation %d %+v got %q", row, i, c, got)
				}
				continue
			}
			var result nat
			switch i {
			case 0:
				result = z.mul(stk, x, y)
			case 1:
				result = z.sqr(stk, x)
			case 2:
				result = z.mulAddWW(x, Word(c.Scalar), Word(c.Carry))
			}
			reused := cap(result) == 0 && cap(storage) == 0 || alias(result, storage)
			got := fmt.Sprintf("%d:%d:%d:%d:%s:%s", len(result), cap(result), code(result == nil), code(reused), text(result[:cap(result)]), text(storage))
			if got != wants[i] || aliasProfile != 1 && !slices.Equal(x, beforeX) || aliasProfile != 2 && !slices.Equal(y, beforeY) {
				t.Fatalf("row %d operation %d %+v got %q", row, i, c, got)
			}
		}
	}
}
