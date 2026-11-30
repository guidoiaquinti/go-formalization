package runtime

import "unsafe"

var goLeanGCBitAddressArena gcBitsArena
var goLeanGCBitAddressSpan, goLeanGCBitAddressNilSpan mspan

func GoLeanGCBitAddress(index uintptr, which, free, scan uint16, bytes *[16]uint8) (
	uintptr, uintptr, uint8, uintptr, uint8, uintptr, uint64, bool, bool, bool,
) {
	for i, b := range bytes {
		goLeanGCBitAddressArena.bits[i].x = b
	}
	bits := &goLeanGCBitAddressArena.bits[0]
	base := uintptr(unsafe.Pointer(&bits.x))
	byteOffset := uintptr(unsafe.Pointer(bits.bytep(uintptr(which)))) - base
	ptr, mask := bits.bitp(index)
	bitOffset := uintptr(unsafe.Pointer(ptr)) - base
	span := &goLeanGCBitAddressSpan
	span.freeindex, span.freeIndexForScan, span.allocBits = free, scan, bits
	alloc := span.allocBitsForIndex(index)
	allocOffset := uintptr(unsafe.Pointer(alloc.bytep)) - base
	span.refillAllocCache(which)
	nilBits := &goLeanGCBitAddressNilSpan
	nilBits.freeindex, nilBits.freeIndexForScan = uint16(index+1), uint16(index+1)
	bothShortCircuited := !nilBits.isFree(index) && !nilBits.isFreeOrNewlyAllocated(index)
	return byteOffset, bitOffset, mask, allocOffset, alloc.mask, alloc.index, span.allocCache,
		span.isFree(index), span.isFreeOrNewlyAllocated(index), bothShortCircuited
}
