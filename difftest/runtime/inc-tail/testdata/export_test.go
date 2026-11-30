package runtime

func GoLeanIncTail(word uint64) (returned, stored uint64) {
	var packed atomicHeadTailIndex
	packed.u.Store(word)
	returned = uint64(packed.incTail())
	stored = packed.u.Load()
	return
}
