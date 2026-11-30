package runtime

func GoLeanHeadTailIndex(h, t uint32, x, old, new uint64) (packed uint64, head, tail, high, low uint32, loaded uint64, ok bool, after, inc, dec, reset uint64) {
	packed = uint64(makeHeadTailIndex(h, t))
	word := headTailIndex(x)
	head, tail = word.head(), word.tail()
	high, low = word.split()
	var a atomicHeadTailIndex
	a.u.Store(x)
	loaded = uint64(a.load())
	ok = a.cas(headTailIndex(old), headTailIndex(new))
	after = a.u.Load()
	a.u.Store(x)
	inc = uint64(a.incHead())
	if inc != a.u.Load() {
		panic("incHead returned a stale word")
	}
	a.u.Store(x)
	dec = uint64(a.decHead())
	if dec != a.u.Load() {
		panic("decHead returned a stale word")
	}
	a.reset()
	reset = a.u.Load()
	return
}
