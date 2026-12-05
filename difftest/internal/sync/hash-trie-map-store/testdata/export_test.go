package sync

import "unsafe"

func GoLeanHashTrieStore(subset, target int, hashProfile, operation int) ([4]int, int, bool) {
	var m HashTrieMap[int, int]
	if hashProfile != 0 {
		m.init()
		m.keyHash = func(key unsafe.Pointer, _ uintptr) uintptr {
			if hashProfile == 1 {
				return 0
			}
			return uintptr(*(*int)(key))
		}
	}
	for key := range 4 {
		if subset&(1<<key) != 0 {
			m.Store(key, 10+key)
		}
	}
	var previous int
	var loaded bool
	switch operation {
	case 1:
		previous, loaded = m.Swap(target, -1)
	case 2:
		previous, loaded = m.LoadOrStore(target, -1)
	case 3:
		previous, loaded = m.LoadAndDelete(target)
	case 4:
		m.Delete(target)
	case 5:
		loaded = m.CompareAndDelete(target, 10+target)
	case 6:
		loaded = m.CompareAndDelete(target, -1)
	case 7:
		loaded = m.CompareAndSwap(target, 10+target, -1)
	case 8:
		loaded = m.CompareAndSwap(target, -2, -1)
	default:
		m.Store(target, -1)
	}
	var values [4]int
	for key := range values {
		if value, ok := m.Load(key); ok {
			values[key] = value
		}
	}
	return values, previous, loaded
}
