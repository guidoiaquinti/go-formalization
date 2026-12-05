package runtime

import "internal/profilerecord"

func GoLeanCopyMemProfile(dst *MemProfileRecord, size, alloc, free int64, stack []uintptr) {
	copyMemProfileRecord(dst, profilerecord.MemProfileRecord{
		ObjectSize: size, AllocObjects: alloc, FreeObjects: free, Stack: stack,
	})
}

func GoLeanCopyBlockProfile(dst *BlockProfileRecord, count, cycles int64, stack []uintptr) {
	copyBlockProfileRecord(dst, profilerecord.BlockProfileRecord{
		Count: count, Cycles: cycles, Stack: stack,
	})
}
