package sync

func GoLeanRuntimeSemacquire(permits *uint32) {
	runtime_Semacquire(permits)
}

func GoLeanRuntimeSemacquireRelease(permits *uint32) {
	runtime_Semrelease(permits, false, 0)
}
