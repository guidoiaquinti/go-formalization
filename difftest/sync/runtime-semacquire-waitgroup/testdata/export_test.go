package sync

//go:noinline
func GoLeanRuntimeSemacquireWaitGroup(permits *uint32, durable bool) {
	runtime_SemacquireWaitGroup(permits, durable)
}

func GoLeanRuntimeSemacquireWaitGroupRelease(permits *uint32) {
	runtime_Semrelease(permits, false, 0)
}
