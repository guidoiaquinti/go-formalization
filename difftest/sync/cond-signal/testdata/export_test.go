package sync

func GoLeanCondSignal(pending, start uint32, copied, broadcast bool) (remaining uint32, raised any) {
	c := new(Cond)
	c.notify.wait, c.notify.notify = start, start
	for range pending {
		runtime_notifyListAdd(&c.notify)
	}
	if copied {
		original := new(copyChecker)
		original.check()
		c.checker = *original
	}
	defer func() {
		raised = recover()
		remaining = c.notify.wait - c.notify.notify
	}()
	if broadcast {
		c.Broadcast()
	} else {
		c.Signal()
	}
	return
}
