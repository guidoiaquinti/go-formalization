package sync

func GoLeanNotifyListAdd(initial uint32) (ticket, wait, notified uint32) {
	var list notifyList
	list.wait, list.notify = initial, initial
	return runtime_notifyListAdd(&list), list.wait, list.notify
}
