package sync

func GoLeanRegisterPoolCleanup(callback func()) {
	runtime_registerPoolCleanup(callback)
}

func GoLeanRestorePoolCleanup() {
	runtime_registerPoolCleanup(poolCleanup)
}
