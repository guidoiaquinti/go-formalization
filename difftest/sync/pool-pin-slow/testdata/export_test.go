package sync

import "unsafe"

func GoLeanPoolPinSlow(size uintptr, hasLocal bool) (bool, bool, uintptr, int, bool) {
	pool := new(Pool)
	if hasLocal {
		pool.local = unsafe.Pointer(&poolLocal{})
	}
	pool.localSize = size
	before := pool.local
	runtime_procPin()
	got, pid := pool.pinSlow()
	after, newSize := pool.local, pool.localSize
	runtime_procUnpin()

	allPoolsMu.Lock()
	registered := false
	for _, candidate := range allPools {
		if candidate == pool {
			registered = true
			break
		}
	}
	allPoolsMu.Unlock()
	return before != after, registered, newSize, pid, after != nil && unsafe.Pointer(got) == after
}
