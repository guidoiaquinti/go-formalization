package runtime

func GoLeanMarkBits(bytes *[2]uint8, mask uint8, index uintptr) (bool, uint8, uint8, uint8, int, uint8, uintptr) {
	value := bytes[0]
	m := markBits{bytep: &bytes[0], mask: mask, index: index}
	marked := m.isMarked()
	m.setMarked()
	set := bytes[0]
	bytes[0] = value
	m.setMarkedNonAtomic()
	setNonAtomic := bytes[0]
	bytes[0] = value
	m.clearMarked()
	cleared := bytes[0]
	m.advance()
	offset := -1
	switch m.bytep {
	case &bytes[0]:
		offset = 0
	case &bytes[1]:
		offset = 1
	}
	return marked, set, setNonAtomic, cleared, offset, m.mask, m.index
}
