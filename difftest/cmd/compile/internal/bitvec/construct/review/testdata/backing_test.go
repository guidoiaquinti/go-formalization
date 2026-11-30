package bitvec

import "testing"

func TestGoLeanConstructBackingControl(t *testing.T) {
	b := NewBulk(33, 2)
	first := b.Next()
	second := b.Next()
	if len(first.B) != 2 || cap(first.B) != 4 || len(second.B) != 2 || cap(second.B) != 2 {
		t.Fatal("unexpected view geometry")
	}
	// Reslicing a regular Go slice within capacity exposes the shared suffix.
	first.B[:4][2] = 78
	if second.B[0] != 78 {
		t.Fatal("first view no longer aliases the following view")
	}
	second.B[1] = 91
	if first.B[:4][3] != 91 {
		t.Fatal("second view no longer aliases the earlier backing array")
	}
	separate := New(33)
	if len(separate.B) != 2 || cap(separate.B) != 2 || separate.B[0] != 0 || separate.B[1] != 0 {
		t.Fatal("fresh vector storage changed")
	}
}
