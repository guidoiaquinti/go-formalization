package sync

func GoLeanWaitGroupWait(count, waiters uint32) (state uint64, permits uint32, panicked any) {
	group := WaitGroup{sema: 1}
	group.state.Store(uint64(count)<<32 | uint64(waiters))
	defer func() {
		panicked = recover()
		state, permits = group.state.Load(), group.sema
	}()
	group.Wait()
	return
}

func GoLeanWaitGroupWaiters(group *WaitGroup) uint32 {
	return uint32(group.state.Load()) & 0x7fffffff
}
