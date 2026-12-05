package sync

func GoLeanWaitGroupAdd(count int32, waiters uint32, delta int) (next int32, remaining, released uint32, panicked any) {
	var group WaitGroup
	group.state.Store(uint64(uint32(count))<<32 | uint64(waiters))
	defer func() {
		panicked = recover()
		state := group.state.Load()
		next, remaining, released = int32(state>>32), uint32(state), group.sema
	}()
	group.Add(delta)
	return
}
