package sync

import "unsafe"

func GoLeanIndexLocal() (badIndex int, stride uintptr) {
	locals := make([]poolLocal, 1<<16)
	stride = unsafe.Sizeof(locals[0])
	base := unsafe.Pointer(&locals[0])
	for i := range locals {
		if got := indexLocal(base, i); got != &locals[i] {
			return i, stride
		}
	}
	return -1, stride
}
