package list

import "testing"

func assertCopyOrder(t *testing.T, l *List, expected []any) []*Element {
	t.Helper()
	if l.len != len(expected) {
		t.Fatalf("length = %d, want %d", l.len, len(expected))
	}
	last := &l.root
	nodes := make([]*Element, 0, len(expected))
	seen := map[*Element]bool{last: true}
	for _, value := range expected {
		node := last.next
		if node == nil || seen[node] || node.prev != last || node.list != l || node.Value != value {
			t.Fatalf("unexpected node after %p, want an unseen node with payload %v", last, value)
		}
		nodes = append(nodes, node)
		seen[node] = true
		last = node
	}
	if last.next != &l.root || l.root.prev != last {
		t.Fatal("sentinel should close the ring")
	}
	return nodes
}

func TestGoLeanListCopyReview(t *testing.T) {
	payload := new(int)
	for _, test := range []struct {
		name      string
		copy      func(*List, *List)
		oldOffset int
		one       []any
	}{
		{"back", (*List).PushBackList, 0, []any{9, payload, nil, 7}},
		{"front", (*List).PushFrontList, 3, []any{payload, nil, 7, 9}},
	} {
		t.Run(test.name, func(t *testing.T) {
			l := New()
			a, b, c := l.PushBack(payload), l.PushBack(nil), l.PushBack(7)
			test.copy(l, l)
			nodes := assertCopyOrder(t, l, []any{payload, nil, 7, payload, nil, 7})
			if nodes[test.oldOffset] != a || nodes[test.oldOffset+1] != b ||
				nodes[test.oldOffset+2] != c {
				t.Fatal("self-copy did not keep original nodes at their original end")
			}

			source := New()
			src := []*Element{source.PushBack(payload), source.PushBack(nil), source.PushBack(7)}
			dst := New()
			dst.PushBack(9)
			test.copy(dst, source)
			assertCopyOrder(t, dst, test.one)
			after := assertCopyOrder(t, source, []any{payload, nil, 7})
			for i, node := range after {
				if node != src[i] {
					t.Fatal("copy changed the source's node identities")
				}
			}

			var zero List
			func() {
				defer func() {
					if recover() == nil || zero.root.next != &zero.root || zero.root.prev != &zero.root {
						t.Fatal("a nil source must panic after the zero-value destination initializes")
					}
				}()
				test.copy(&zero, nil)
			}()
		})
	}
}
