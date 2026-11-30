package runtime

var goLeanSpanStateBox mSpanStateBox

func GoLeanSpanState(old, value uint8) (uint8, uint8, uint8) {
	b := &goLeanSpanStateBox
	b.s.Store(old)
	first := b.get()
	b.set(mSpanState(value))
	return uint8(first), b.s.Load(), uint8(b.get())
}

func GoLeanNilSpanState(write bool) {
	var b *mSpanStateBox
	if write {
		b.set(1)
		return
	}
	b.get()
}
