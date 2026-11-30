package runtime

import "internal/runtime/gc"

const GoLeanNextFreeLimit = gc.MaxObjsPerSpan

var goLeanNextFreeArena gcBitsArena
var goLeanNextFreeSpan mspan

func GoLeanNextFreeIndex(first, limit uint16, cache uint64, bytes *[128]uint8) (uint16, uint16, uint64) {
	for i, b := range bytes {
		goLeanNextFreeArena.bits[i].x = b
	}
	span := &goLeanNextFreeSpan
	span.freeindex, span.nelems, span.allocCache = first, limit, cache
	span.allocBits = &goLeanNextFreeArena.bits[0]
	result := span.nextFreeIndex()
	return result, span.freeindex, span.allocCache
}
