package sync

import "unsafe"

func GoLeanPoolRaceAddr() (matches bool, failingAddress uintptr) {
	var backing [1 << 16]byte
	for i := range backing {
		p := &backing[i]
		addr := uintptr(unsafe.Pointer(p))
		// The requested slot occupies bits 16 through 22 of the product.
		slot := (uint64(addr) * 0x85ebca6b & 0x7f0000) / 0x10000
		if poolRaceAddr(p) != unsafe.Pointer(&poolRaceHash[slot]) {
			return false, addr
		}
	}
	return poolRaceAddr(nil) == unsafe.Pointer(&poolRaceHash[0]), 0
}
