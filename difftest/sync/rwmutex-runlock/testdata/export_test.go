package sync

func GoLeanRWMutexRUnlock(count int32) (int32, int32, uint32) {
	var rw RWMutex
	rw.readerCount.Store(count)
	rw.readerWait.Store(1)
	rw.RUnlock()
	return rw.readerCount.Load(), rw.readerWait.Load(), rw.writerSem
}
