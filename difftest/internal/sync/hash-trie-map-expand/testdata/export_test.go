package sync

import (
	"internal/goarch"
	"unsafe"
)

func GoLeanHashTrieExpand(depth, oldSlot, newSlot int) bool {
	var m HashTrieMap[int, int]
	shift := 8*goarch.PtrSize - 4
	offset := shift - 4*(depth+1)
	m.keyHash = func(unsafe.Pointer, uintptr) uintptr { return uintptr(oldSlot) << offset }
	parent := newIndirectNode[int, int](nil)
	old, next, tail := newEntryNode(0, 10), newEntryNode(1, 21), newEntryNode(2, 32)
	old.overflow.Store(tail)
	current := m.expand(old, next, uintptr(newSlot)<<offset, uint(shift), parent)
	if oldSlot == newSlot {
		return current == &next.node && next.overflow.Load() == old && old.overflow.Load() == tail
	}
	for level := 0; level <= depth; level++ {
		if current == nil || current.isEntry {
			return false
		}
		branch := current.indirect()
		if branch.parent != parent {
			return false
		}
		if level == depth {
			for i := range branch.children {
				var want *node[int, int]
				switch i {
				case oldSlot:
					want = &old.node
				case newSlot:
					want = &next.node
				}
				if branch.children[i].Load() != want {
					return false
				}
			}
			return next.overflow.Load() == nil && old.overflow.Load() == tail
		}
		for i := 1; i < len(branch.children); i++ {
			if branch.children[i].Load() != nil {
				return false
			}
		}
		parent, current = branch, branch.children[0].Load()
	}
	return false
}
