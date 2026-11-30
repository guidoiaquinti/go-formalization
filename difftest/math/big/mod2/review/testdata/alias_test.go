package big

import "testing"

func TestGoLeanMod2SharedAlias(t *testing.T) {
	for _, n := range []uint{1, _W + 1} {
		x := nat(nil).lsh(natOne, n)
		control := nat(nil).subMod2N(x, x, n)
		if len(control) != 0 {
			t.Fatalf("n=%d with disjoint receiver returned %v", n, control)
		}
		got := x.subMod2N(x, x, n)
		want := nat(nil).lsh(natOne, n)
		if got.cmp(want) != 0 {
			t.Fatalf("n=%d with shared receiver and operands returned %v, want %v", n, got, want)
		}
		t.Logf("n=%d with all operands sharing storage returns %s, disjoint receiver returns 0", n, (&Int{abs: got}).String())
	}
}

func TestGoLeanMod2DirtyReceiver(t *testing.T) {
	x, y := nat{8}, nat{3}
	dst := nat{_M, _M, _M}
	truncated := dst.trunc(x, 3)
	if len(truncated) != 0 || x[0] != 8 {
		t.Fatalf("truncation yielded %v or changed the disjoint operand %v", truncated, x)
	}
	difference := dst.subMod2N(x, y, 3)
	if len(difference) != 1 || difference[0] != 5 || x[0] != 8 || y[0] != 3 {
		t.Fatalf("difference yielded %v or changed disjoint operands %v, %v", difference, x, y)
	}
}

func TestGoLeanMod2Independent(t *testing.T) {
	t.Run("literalOutcomes", TestGoLeanMod2)
	t.Run("allShared", TestGoLeanMod2SharedAlias)
	t.Run("dirtyReceiver", TestGoLeanMod2DirtyReceiver)
}
