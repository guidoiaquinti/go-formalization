package sync

func GoLeanRWMutexUnlock(waiters int32) (int32, uint32, bool) {
	var rw RWMutex
	rw.Lock()
	// Represent queued readers without relying on scheduler timing.
	rw.readerCount.Add(waiters)
	rw.Unlock()
	acquired := rw.w.TryLock()
	if acquired {
		rw.w.Unlock()
	}
	return rw.readerCount.Load(), rw.readerSem, acquired
}
