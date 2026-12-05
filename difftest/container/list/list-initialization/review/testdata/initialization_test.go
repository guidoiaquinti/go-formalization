package list

import "testing"

func TestGoLeanListInitializationReview(t *testing.T) {
	other := New()
	list := &List{len: -4}
	list.root = Element{next: &other.root, prev: &other.root, list: other, Value: 19}
	if got := list.Init(); got != list || list.len != 0 ||
		list.root.next != &list.root || list.root.prev != &list.root ||
		list.root.list != other || list.root.Value != 19 {
		t.Fatal("Init must reset links and length without clearing the sentinel owner or payload")
	}
	list.root.prev = nil
	list.len = 7
	list.lazyInit()
	if list.root.prev != nil || list.len != 7 {
		t.Fatal("lazyInit must leave a header with a forward link alone")
	}
	list.root.next = nil
	list.lazyInit()
	if list.root.next != &list.root || list.root.prev != &list.root || list.len != 0 {
		t.Fatal("lazyInit must reset a header with no forward link")
	}

	node := &Element{list: list, prev: &other.root, next: &list.root}
	if got := node.Prev(); got != &other.root {
		t.Fatal("Prev must inspect the backward link and only hide its own sentinel")
	}
	node.prev = &list.root
	if got := node.Prev(); got != nil {
		t.Fatal("Prev must hide its own sentinel")
	}

	a, b := New(), New()
	a.PushBack(5)
	if a == b || b.len != 0 || b.root.next != &b.root || b.root.prev != &b.root {
		t.Fatal("New must return distinct initialized empty lists")
	}
}
