package list

import "testing"

func TestGoLeanListOperationsReview(t *testing.T) {
	header := &List{len: -7}
	if got := header.Len(); got != -7 {
		t.Fatalf("Len = %d, want the stored negative fixture value", got)
	}

	owner, other := New(), New()
	element := &Element{list: owner, next: &other.root}
	if got := element.Next(); got != &other.root {
		t.Fatal("Next must compare against its own sentinel")
	}
	element.next = &owner.root
	if got := element.Next(); got != nil {
		t.Fatal("Next must hide the owning sentinel")
	}

	var initializedLazily List
	first := initializedLazily.PushBack(7)
	second := initializedLazily.PushBack(7)
	if first == second || initializedLazily.Front() != first ||
		initializedLazily.Back() != second || first.Next() != second ||
		second.Prev() != first || initializedLazily.Len() != 2 || second.Value != 7 {
		t.Fatal("PushBack must retain the first node and append a distinct tail")
	}
}
