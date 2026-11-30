package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanFloatConversions(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_BIG_FLOAT_CONVERSIONS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Kind, Offset      int
			Negative          bool
			Significand, Want string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned Float conversion rows", i)
				return
			}
			t.Fatal(err)
		}
		sig, ok := new(Int).SetString(c.Significand, 10)
		if !ok {
			t.Fatal(c.Significand)
		}
		x := new(Float).SetPrec(192)
		if c.Kind == 1 {
			x.SetInt(sig)
			x.SetMantExp(x, c.Offset)
		}
		if c.Kind == 2 {
			x.SetInf(c.Negative)
		}
		x.neg = c.Negative
		before := x.Text('p', 0)
		u, ua := x.Uint64()
		s, sa := x.Int64()
		intDest, ratDest := NewInt(71), NewRat(71, 4)
		n, na := x.Int(intDest)
		q, qa := x.Rat(ratDest)
		allocatedInt, aa := x.Int(nil)
		allocatedRat, ra := x.Rat(nil)
		intText, ratText := "nil", "nil"
		if x.IsInf() {
			if n != nil || q != nil || allocatedInt != nil || allocatedRat != nil ||
				intDest.Int64() != 71 || ratDest.String() != "71/4" {
				t.Fatal("changed destination on infinity")
			}
		} else {
			if n != intDest || q != ratDest || n.Cmp(allocatedInt) != 0 || q.Cmp(allocatedRat) != 0 {
				t.Fatal("changed conversion with an allocated destination")
			}
			intText, ratText = n.String(), q.String()
		}
		if na != aa || qa != ra || x.Text('p', 0) != before {
			t.Fatal("changed accuracy or source")
		}
		if got := fmt.Sprintf("%d:%d|%d:%d|%s:%d|%s:%d", u, ua, s, sa, intText, na, ratText, qa); got != c.Want {
			t.Fatalf("row %d %+v gave %s", i, c, got)
		}
	}
}
