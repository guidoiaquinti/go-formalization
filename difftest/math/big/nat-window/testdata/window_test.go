package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
)

func TestGoLeanNatWindow(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_NAT_WINDOW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	type window struct {
		Storage, Size, Start, End int
	}
	for row := 0; ; row++ {
		var c struct {
			X, Y window
			Want string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned slice-window rows", row)
				return
			}
			t.Fatal(err)
		}
		var sizes [3]int
		sizes[c.X.Storage], sizes[c.Y.Storage] = c.X.Size, c.Y.Size
		makeStore := func(n int) nat {
			z := make(nat, n)
			for j := range z {
				z[j] = Word(2 * (j + 1))
			}
			return z
		}
		stores := [3]nat{nil, makeStore(sizes[1]), makeStore(sizes[2])}
		x, y := stores[c.X.Storage][c.X.Start:c.X.End], stores[c.Y.Storage][c.Y.Start:c.Y.End]
		beforeX, beforeY := slices.Clone(stores[1]), slices.Clone(stores[2])
		got := fmt.Sprintf("%t:%t", alias(x, y), same(x, y))
		if got != c.Want || !slices.Equal(stores[1], beforeX) || !slices.Equal(stores[2], beforeY) {
			t.Fatalf("row %d %+v got %s or changed storage", row, c, got)
		}
	}
}
