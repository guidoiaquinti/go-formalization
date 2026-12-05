package sync

import "unsafe"

func GoLeanPoolPinNil() (raised any) {
	defer func() { raised = recover() }()
	var pool *Pool
	pool.pin()
	runtime_procUnpin()
	return nil
}

func GoLeanPoolPinCached() (bool, int) {
	var local poolLocal
	pool := Pool{local: unsafe.Pointer(&local), localSize: 1}
	got, pid := pool.pin()
	runtime_procUnpin()
	return got == &local, pid
}

func GoLeanPoolPinCold() (bool, uintptr, int) {
	pool := new(Pool)
	got, pid := pool.pin()
	local, size := pool.local, pool.localSize
	runtime_procUnpin()
	return local != nil && unsafe.Pointer(got) == local, size, pid
}
