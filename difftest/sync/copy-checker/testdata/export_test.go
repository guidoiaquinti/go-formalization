package sync

import "unsafe"

func GoLeanCopyChecker(profile int) (matches bool, raised any) {
	receiver, original := new(copyChecker), new(copyChecker)
	switch profile {
	case 0:
		receiver = nil
	case 2:
		receiver.check()
	case 3:
		original.check()
		*receiver = *original
	}
	defer func() {
		raised = recover()
		if profile == 3 {
			matches = *receiver == *original
		}
	}()
	receiver.check()
	return uintptr(*receiver) == uintptr(unsafe.Pointer(receiver)), nil
}
