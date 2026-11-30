package bitvec

import "testing"

func TestGoLeanBitVecMutationView(t *testing.T) {
	backing := []uint32{1 << 31, 1, 42}
	view := BitVec{33, backing[:2]}
	view.Set(0)
	view.Unset(32)
	if view.N != 33 || len(view.B) != 2 || backing[0] != 1<<31|1 || backing[1] != 0 || backing[2] != 42 {
		t.Fatal("indexed mutation changed vector geometry or touched an unrelated bit")
	}
	view.Clear()
	if view.N != 33 || len(view.B) != 2 || backing[0] != 0 || backing[1] != 0 || backing[2] != 42 {
		t.Fatal("Clear did not preserve size and spare backing")
	}
}
