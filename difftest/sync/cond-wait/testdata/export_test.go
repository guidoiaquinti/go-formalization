package sync

type goLeanWaitLocker struct {
	unlock, lock func()
}

func (l goLeanWaitLocker) Unlock() { l.unlock() }
func (l goLeanWaitLocker) Lock()   { l.lock() }

func GoLeanCondWait(profile int) (registered, notified uint32, calls string, raised any) {
	c := new(Cond)
	if profile == 3 {
		original := new(copyChecker)
		original.check()
		c.checker = *original
	}
	c.L = goLeanWaitLocker{
		unlock: func() {
			calls += "unlock"
			if c.notify.wait != 1 || c.notify.notify != 0 {
				panic("unexpected ticket state before unlock")
			}
			if profile == 1 {
				panic("unlock failed")
			}
			// Notify synchronously before Wait enters the runtime wait, so no
			// goroutine needs to be parked to test the ticket handoff.
			c.Signal()
		},
		lock: func() {
			calls += " lock"
			if c.notify.notify != 1 {
				panic("unexpected ticket state before relock")
			}
			if profile == 2 {
				panic("lock failed")
			}
		},
	}
	defer func() {
		raised = recover()
		registered, notified = c.notify.wait, c.notify.notify
	}()
	c.Wait()
	return
}
