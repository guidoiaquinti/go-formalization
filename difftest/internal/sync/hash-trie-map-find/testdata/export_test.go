package sync

import (
	"internal/goarch"
	"unsafe"
)

func GoLeanHashTrieFind(key, mode int) bool {
	var m HashTrieMap[int, int]
	m.init()
	root := m.root.Load()
	child := newIndirectNode(root)
	tail, head := newEntryNode(0, 0), newEntryNode(1, 21)
	head.overflow.Store(tail)
	child.children[1].Store(&head.node)
	root.children[0].Store(&child.node)
	shift := uint(8*goarch.PtrSize - 8)
	hash := uintptr(1) << shift
	switch key {
	case 3:
		hash = 1 << (shift + 4)
	case 4:
		hash = 2 << shift
	}
	value := key * 21
	if mode == 2 {
		value++
	}
	var equal equalFunc
	if mode != 0 {
		equal = func(a, b unsafe.Pointer) bool { return *(*int)(a) == *(*int)(b) }
	}
	parent, gotShift, slot, node := m.find(key, hash, equal, value)
	if parent != nil {
		defer parent.mu.Unlock()
	}
	if key >= 2 || mode == 2 {
		return parent == nil && node == nil
	}
	return parent == child && gotShift == shift && slot == &child.children[1] && node == &head.node
}
