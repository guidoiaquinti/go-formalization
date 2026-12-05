package sync

func GoLeanNotifyListWait(start, size, selected uint32) bool {
	var list notifyList
	list.wait, list.notify = start, start
	var ticket uint32
	for i := range size {
		issued := runtime_notifyListAdd(&list)
		if i == selected {
			ticket = issued
		}
	}
	runtime_notifyListNotifyAll(&list)
	runtime_notifyListWait(&list, ticket)
	return list.wait == start+size && list.notify == start+size && list.head == nil && list.tail == nil
}
