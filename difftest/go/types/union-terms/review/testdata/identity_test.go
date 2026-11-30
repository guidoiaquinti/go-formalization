package types

import "testing"

func TestGoLeanUnionTermIdentityControl(t *testing.T) {
	first := NewTerm(true, Typ[String])
	second := NewTerm(false, Typ[Int])
	replacement := NewTerm(false, Typ[Int])
	if second == replacement || replacement.Type() != Typ[Int] || replacement.Tilde() {
		t.Fatal("NewTerm lost distinct allocation or field identity")
	}
	entries := []*Term{first, second}
	u := NewUnion(entries)
	seq := u.Terms()
	entries[1] = replacement
	if u.Len() != 2 || u.Term(0) != first || u.Term(1) != replacement || u.Underlying() != u {
		t.Fatal("union lost slice backing or pointer identity")
	}
	calls := 0
	seq(func(term *Term) bool {
		calls++
		if term != first {
			t.Fatal("wrong first term")
		}
		return false
	})
	if calls != 1 {
		t.Fatalf("got %d calls after stop, want 1", calls)
	}
	calls = 0
	seq(func(term *Term) bool {
		if calls >= len(entries) || term != entries[calls] {
			t.Fatal("wrong term after restarting iteration")
		}
		calls++
		return true
	})
	if calls != 2 {
		t.Fatalf("got %d calls on restart, want 2", calls)
	}
}
