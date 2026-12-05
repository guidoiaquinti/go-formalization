package sync

//go:noinline
func GoLeanRuntimeSemacquireRWMutexR(permits *uint32, lifo bool, skipframes int) {
	runtime_SemacquireRWMutexR(permits, lifo, skipframes)
}

//go:noinline
func GoLeanRuntimeSemacquireRWMutex(permits *uint32, lifo bool, skipframes int) {
	runtime_SemacquireRWMutex(permits, lifo, skipframes)
}

func GoLeanRuntimeSemacquireRWMutexRelease(permits *uint32) {
	runtime_Semrelease(permits, true, 0)
}
