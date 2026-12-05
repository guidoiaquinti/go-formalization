package sync

func GoLeanWaitGroupDone(count, waiters uint32) (next int32, remaining, released uint32, panicked any) {
	var group WaitGroup
	group.state.Store(uint64(count)<<32 | uint64(waiters))
	defer func() {
		panicked = recover()
		state := group.state.Load()
		next, remaining, released = int32(state>>32), uint32(state), group.sema
	}()
	group.Done()
	return
}
