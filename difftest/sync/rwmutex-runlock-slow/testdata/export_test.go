package sync

func GoLeanRWMutexRUnlockSlow(r, waiters int32) (int32, uint32) {
	var rw RWMutex
	rw.readerWait.Store(waiters)
	rw.rUnlockSlow(r)
	return rw.readerWait.Load(), rw.writerSem
}
