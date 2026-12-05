package sync

//go:noinline
func GoLeanRuntimeSemacquireMutex(permits *uint32, lifo bool, skipframes int) {
	runtime_SemacquireMutex(permits, lifo, skipframes)
}

func GoLeanRuntimeSemacquireMutexRelease(permits *uint32) {
	runtime_Semrelease(permits, true, 0)
}
