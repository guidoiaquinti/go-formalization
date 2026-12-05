package list

import "testing"

func reviewSplice(t *testing.T, l *List, e, prev, next *Element, value int, length int) {
	t.Helper()
	if e == nil || e == prev || e == next || e.list != l || e.Value != value ||
		e.prev != prev || e.next != next || prev.next != e || next.prev != e || l.len != length {
		t.Fatal("insertion must update both directions, preserve payload, and increase length once")
	}
}

func TestGoLeanListInsertionReview(t *testing.T) {
	l := New()
	candidate := &Element{Value: 31}
	if got := l.insert(candidate, &l.root); got != candidate {
		t.Fatal("insert must return the supplied element")
	}
	reviewSplice(t, l, candidate, &l.root, &l.root, 31, 1)
	second := l.insertValue(31, candidate)
	reviewSplice(t, l, second, candidate, &l.root, 31, 2)

	var lazy List
	first := lazy.PushFront(72)
	reviewSplice(t, &lazy, first, &lazy.root, &lazy.root, 72, 1)
	head := lazy.PushFront(72)
	reviewSplice(t, &lazy, head, &lazy.root, first, 72, 2)

	before := l.InsertBefore(26, second)
	reviewSplice(t, l, before, candidate, second, 26, 3)
	after := l.InsertAfter(27, second)
	reviewSplice(t, l, after, second, &l.root, 27, 4)

	foreign := lazy.Front()
	if l.InsertBefore(28, foreign) != nil || l.InsertAfter(29, foreign) != nil ||
		l.len != 4 || lazy.len != 2 || lazy.Front() != foreign || l.Back() != after {
		t.Fatal("foreign marks must leave both lists unchanged")
	}
	for _, insert := range []func(any, *Element) *Element{l.InsertBefore, l.InsertAfter} {
		func() {
			defer func() {
				if recover() == nil || l.len != 4 || l.Back() != after {
					t.Error("nil mark must panic before changing the list")
				}
			}()
			insert(30, nil)
		}()
	}
}
