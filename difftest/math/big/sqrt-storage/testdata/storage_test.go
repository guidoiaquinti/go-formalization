package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanSqrtStorage(t *testing.T) {
	if threeOnce.v != nil {
		t.Fatal("fixture requires an uninitialized constant")
	}
	const workers = 16
	start := make(chan struct{})
	values := make(chan *Float, workers)
	for range workers {
		go func() { <-start; values <- three() }()
	}
	close(start)
	first := <-values
	for range workers - 1 {
		if next := <-values; next != first {
			t.Fatal("initial callers got distinct constants")
		}
	}
	if first == nil || first.Prec() != 53 || first.Signbit() || first.Mode() != ToNearestEven || first.Acc() != Exact || first.Cmp(NewFloat(3)) != 0 {
		t.Fatal("constant has wrong initial state")
	}
	f, err := os.Open(os.Getenv("GOLEAN_SQRT_STORAGE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	for row := 0; ; row++ {
		var c struct {
			Precision int
			Want      string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned square-root storage rows", row)
				return
			}
			t.Fatal(err)
		}
		x, y := newFloat(uint32(c.Precision)), newFloat(uint32(c.Precision))
		if x == y || x.form != zero || x.neg || x.prec != 0 || x.mode != ToNearestEven || x.acc != Exact || x.exp != 0 {
			t.Fatalf("row %d: initial state or receiver identity", row)
		}
		for _, word := range x.mant[:cap(x.mant)] {
			if word != 0 {
				t.Fatal("nonzero backing word")
			}
		}
		if len(x.mant) > 0 {
			x.mant[0] = 71
			if y.mant[0] != 0 {
				t.Fatal("new mantissae share backing")
			}
		}
		v, _ := first.Int64()
		got := fmt.Sprintf("%d:%d:%t|%d:%d:%t", len(x.mant), cap(x.mant), x.mant == nil, v, first.Prec(), three() == first)
		if got != c.Want {
			t.Fatalf("row %d %+v got %q", row, c, got)
		}
	}
}
