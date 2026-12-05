package sync

import (
	"internal/goarch"
	"unsafe"
)

func GoLeanHashTrieLoad(populated bool, query int) (int, bool, bool) {
	var m HashTrieMap[int, int]
	if populated {
		m.init()
		m.keyHash = func(key unsafe.Pointer, _ uintptr) uintptr {
			switch *(*int)(key) {
			case 2:
				return 1 << (8*goarch.PtrSize - 8)
			case 3:
				return 1 << (8*goarch.PtrSize - 4)
			case 5:
				return 2 << (8*goarch.PtrSize - 8)
			default:
				return 0
			}
		}
		for key := range 3 {
			m.Store(key, key*21)
		}
	}
	value, found := m.Load(query)
	return value, found, m.inited.Load() == 1
}

func goLeanLookupChain(populated bool) *entry[int, int] {
	var head *entry[int, int]
	if populated {
		for key := range 3 {
			next := &entry[int, int]{key: key, value: key * 21}
			next.overflow.Store(head)
			head = next
		}
	}
	return head
}

func GoLeanHashTrieEntryLookup(populated bool, query int) (int, bool) {
	return goLeanLookupChain(populated).lookup(query)
}

func GoLeanHashTrieEntryLookupWithValue(populated bool, query, mode int) (int, bool, int) {
	head := goLeanLookupChain(populated)
	value := query * 21
	if mode != 1 {
		value++
	}
	calls := 0
	var equal equalFunc
	if mode != 0 {
		equal = func(a, b unsafe.Pointer) bool {
			calls++
			return *(*int)(a) == *(*int)(b)
		}
	}
	actual, found := head.lookupWithValue(query, value, equal)
	return actual, found, calls
}
