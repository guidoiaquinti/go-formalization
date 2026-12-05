package sync

func GoLeanNotifyListNotifyOne(start, pending uint32, all bool) (wait, notified uint32) {
	var list notifyList
	list.wait, list.notify = start, start
	for range pending {
		runtime_notifyListAdd(&list)
	}
	if all {
		runtime_notifyListNotifyAll(&list)
	} else {
		runtime_notifyListNotifyOne(&list)
	}
	return list.wait, list.notify
}
