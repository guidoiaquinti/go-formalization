package sync

import (
	"internal/goarch"
	"unsafe"
)

func GoLeanHashTrieRange(populated, direct bool, yield func(int, int) bool) bool {
	var m HashTrieMap[int, int]
	if populated {
		m.init()
		m.keyHash = func(key unsafe.Pointer, _ uintptr) uintptr {
			switch *(*int)(key) {
			case 2:
				return 1 << (8*goarch.PtrSize - 8)
			case 3:
				return 1 << (8*goarch.PtrSize - 4)
			default:
				return 0
			}
		}
		for key := range 4 {
			m.Store(key, key*21)
		}
	}
	if direct {
		m.init()
		return m.iter(m.root.Load(), yield)
	}
	m.Range(yield)
	return m.inited.Load() == 1
}
