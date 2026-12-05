package sync

import "unsafe"

func GoLeanNotifyListCheck(delta int) {
	size := unsafe.Sizeof(notifyList{})
	runtime_notifyListCheck(uintptr(int(size) + delta))
}

func GoLeanNotifyListSize() uintptr {
	return unsafe.Sizeof(notifyList{})
}
