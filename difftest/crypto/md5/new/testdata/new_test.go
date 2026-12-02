package md5

import "testing"

func TestGoLeanMD5New(t *testing.T) {
	want := digest{s: [4]uint32{0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476}}
	fresh := func() *digest {
		t.Helper()
		value := New()
		state, ok := value.(*digest)
		if !ok || state == nil || *state != want {
			t.Fatalf("New returned %T with state %+v, want %+v", value, value, want)
		}
		return state
	}

	first, second := fresh(), fresh()
	first.s[0] = 0
	first.x[0] = 0xff
	first.nx, first.len = 1, 1
	third := fresh()
	if first == second || first == third || second == third || *second != want {
		t.Fatal("New did not return independent digest state")
	}
}
