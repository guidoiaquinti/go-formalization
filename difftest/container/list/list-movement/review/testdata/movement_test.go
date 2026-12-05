package list

import "testing"

func movementList() (*List, [4]*Element) {
	l := New()
	return l, [4]*Element{l.PushBack(20), l.PushBack(21), l.PushBack(22), l.PushBack(23)}
}

func assertMovement(t *testing.T, l *List, nodes [4]*Element, order ...int) {
	t.Helper()
	if l.Len() != len(order) {
		t.Fatalf("length = %d, want %d", l.Len(), len(order))
	}
	last := &l.root
	for _, id := range order {
		next := nodes[id]
		if last.next != next || next.prev != last || next.list != l || next.Value != 20+id {
			t.Fatalf("wrong links, owner or payload at node %d", id)
		}
		last = next
	}
	if last.next != &l.root || l.root.prev != last {
		t.Fatal("sentinel should close the ring")
	}
}

func TestGoLeanListMovementReview(t *testing.T) {
	l, e := movementList()
	l.move(e[1], e[2])
	assertMovement(t, l, e, 0, 2, 1, 3)
	l.move(e[1], e[1])
	assertMovement(t, l, e, 0, 2, 1, 3)

	l, e = movementList()
	l.MoveToFront(e[3])
	assertMovement(t, l, e, 3, 0, 1, 2)
	l.MoveToBack(e[0])
	assertMovement(t, l, e, 3, 1, 2, 0)

	l, e = movementList()
	l.MoveBefore(e[3], e[1])
	assertMovement(t, l, e, 0, 3, 1, 2)
	l.MoveAfter(e[0], e[1])
	assertMovement(t, l, e, 3, 1, 0, 2)

	foreign := New().PushBack(-1)
	l.MoveBefore(foreign, nil)
	l.MoveAfter(foreign, nil)
	l.MoveToFront(foreign)
	l.MoveToBack(foreign)
	assertMovement(t, l, e, 3, 1, 0, 2)

	l, e = movementList()
	l.remove(e[1])
	assertMovement(t, l, e, 0, 2, 3)
	assertDetached := func(n *Element, value int) {
		t.Helper()
		if n.prev != nil || n.next != nil || n.list != nil || n.Value != value {
			t.Fatal("removed element keeps payload and clears links and owner")
		}
	}
	assertDetached(e[1], 21)
	if got := l.Remove(e[0]); got != 20 {
		t.Fatalf("Remove returned %v, want 20", got)
	}
	assertMovement(t, l, e, 2, 3)
	assertDetached(e[0], 20)
	if got := l.Remove(foreign); got != -1 || foreign.list == nil {
		t.Fatal("Remove should return the foreign element's payload without detaching it")
	}
	assertMovement(t, l, e, 2, 3)
}
