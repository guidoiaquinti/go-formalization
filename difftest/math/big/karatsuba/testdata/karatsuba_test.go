package big

import (
	"encoding/gob"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanKaratsuba(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_KARATSUBA"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	parse := func(s string, n int) nat {
		x, ok := new(Int).SetString(s, 10)
		if !ok || len(x.abs) > n {
			t.Fatal("invalid input magnitude")
		}
		words := make(nat, n)
		copy(words, x.abs)
		return words
	}
	stk := getStack()
	defer stk.free()
	for row := 0; ; row++ {
		var c struct {
			X, Y, Want                    string
			N, M, ProductSize, SquareSize int
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned Karatsuba rows", row)
				return
			}
			t.Fatal(err)
		}
		x, y := parse(c.X, c.N), parse(c.Y, c.M)
		a, b := slices.Clone(x), slices.Clone(y)
		var output []string
		for i, size := range []int{c.ProductSize, c.SquareSize} {
			dst := make(nat, size+2)
			for j := range dst {
				dst[j] = 42
			}
			before := slices.Clone(dst)
			call := func() (result string) {
				defer func() {
					if fault := recover(); fault != nil {
						result = "panic:" + fault.(string)
					}
				}()
				if i == 0 {
					karatsuba(stk, dst[:size], x, y)
				} else {
					karatsubaSqr(stk, dst[:size], x)
				}
				return (&Int{abs: dst[:size].norm()}).String()
			}
			result := call()
			if dst[size] != 42 || dst[size+1] != 42 || strings.HasPrefix(result, "panic:") && !slices.Equal(dst, before) {
				t.Fatalf("row %d operation %d overwrote protected destination words", row, i)
			}
			output = append(output, result)
		}
		if got := strings.Join(output, "|"); got != c.Want || !slices.Equal(x, a) || !slices.Equal(y, b) {
			t.Fatalf("row %d %+v Go %q or changed input", row, c, got)
		}
	}
}
