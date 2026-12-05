package sync

func GoLeanNoCopyMethods(present bool) {
	var receiver *noCopy
	if present {
		receiver = new(noCopy)
	}
	receiver.Lock()
	receiver.Unlock()
}
