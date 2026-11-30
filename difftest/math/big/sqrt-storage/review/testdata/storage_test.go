package big

import "testing"

func TestGoLeanReviewSqrtStorage(t *testing.T) {
	for _, row := range []struct {
		p                uint32
		length, capacity int
	}{
		{_W - 1, 0, 0},
		{_W, 2, 6},
		{2*_W - 1, 2, 6},
		{2 * _W, 4, 8},
	} {
		x, y := newFloat(row.p), newFloat(row.p)
		if x == y || x.Signbit() || x.Sign() != 0 || x.Prec() != 0 || x.Mode() != ToNearestEven || x.Acc() != Exact {
			t.Fatalf("precision %d: wrong independent zero-valued float", row.p)
		}
		if len(x.mant) != row.length || cap(x.mant) != row.capacity || (x.mant == nil) != (row.capacity == 0) {
			t.Fatalf("precision %d: length=%d cap=%d nil=%t", row.p, len(x.mant), cap(x.mant), x.mant == nil)
		}
		if row.capacity != 0 {
			a, b := x.mant[:cap(x.mant)], y.mant[:cap(y.mant)]
			if a[len(a)-1] != 0 || b[len(b)-1] != 0 {
				t.Fatal("allocator reserve must start zeroed")
			}
			a[len(a)-1] = 93
			if b[len(b)-1] != 0 {
				t.Fatal("allocation reserve aliases subsequent buffer")
			}
		}
	}
	first := three()
	n, acc := first.Int64()
	if n != 3 || acc != Exact || first.Prec() != 53 || first.Signbit() || first.Mode() != ToNearestEven || first.Acc() != Exact {
		t.Fatalf("unexpected constant metadata: %v, prec=%d", first, first.Prec())
	}
	if first == NewFloat(3) || first != three() {
		t.Fatal("three must preserve the specific cached pointer")
	}
}
