package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanFloatPow5(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLOAT_POW5"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	for row := 0; ; row++ {
		var c struct {
			N, Precision, Mode, Prior int
			Want                      string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned Float.pow5 rows", row)
				return
			}
			t.Fatal(err)
		}
		z := new(Float).SetPrec(uint(c.Precision)).SetMode(RoundingMode(c.Mode))
		z.neg = c.Prior%2 == 1
		if c.Prior >= 2 {
			z.form = inf
		}
		if z.pow5(uint64(c.N)) != z {
			t.Fatal("receiver identity changed")
		}
		if got := fmt.Sprintf("%s:%d:%d:%d", z.Text('b', 0), z.Prec(), z.Mode(), z.Acc()); got != c.Want {
			t.Fatalf("row %d %+v Go %q", row, c, got)
		}
	}
}
