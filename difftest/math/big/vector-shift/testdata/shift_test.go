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

func TestGoLeanVectorShift(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_VECTOR_SHIFT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	const sentinel = Word(0xA3)
	for row := 0; ; row++ {
		var c struct {
			N, Shift int
			X, Want  string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned vector shift rows", row)
				return
			}
			t.Fatal(err)
		}
		n, ok := new(Int).SetString(c.X, 10)
		if !ok || len(n.abs) > c.N {
			t.Fatal("fixture does not fit")
		}
		want := strings.Split(c.Want, "|")
		for i, op := range []func([]Word, []Word, uint) Word{lshVU, lshVU_g, shlVU, rshVU, rshVU_g} {
			if c.Shift == 0 && (i == 0 || i == 3) {
				continue
			}
			for alias := range 2 {
				x := make([]Word, c.N+2)
				x[0], x[c.N+1] = sentinel, sentinel
				copy(x[1:c.N+1], n.abs)
				original := slices.Clone(x)
				z := make([]Word, c.N+2)
				z[0], z[c.N+1] = sentinel, sentinel
				if alias == 1 {
					z = x
				}
				body := z[1 : c.N+1]
				result := op(body, x[1:c.N+1], uint(c.Shift))
				got := fmt.Sprintf("%s:%d", (&Int{abs: nat(body).norm()}).String(), result)
				if got != want[i/3] || z[0] != sentinel || z[c.N+1] != sentinel ||
					alias == 0 && !slices.Equal(x, original) {
					t.Fatalf("row %d function %d alias %d %+v got %q", row, i, alias, c, got)
				}
			}
		}
	}
}
