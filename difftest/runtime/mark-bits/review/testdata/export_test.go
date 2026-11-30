package runtime

func GoLeanMarkBitsIndependentTrace(memory *[3]uint8) ([3]bool, [3]uintptr, [3]uint8, bool) {
	m := markBits{bytep: &memory[0], mask: 64, index: ^uintptr(0) - 1}
	before := m.isMarked()
	m.setMarked()
	m.advance()
	indices := [3]uintptr{m.index}
	masks := [3]uint8{m.mask}
	afterSet := m.isMarked()
	m.clearMarked()
	m.advance()
	indices[1] = m.index
	masks[1] = m.mask
	following := m.isMarked()
	m.setMarkedNonAtomic()
	m.advance()
	indices[2] = m.index
	masks[2] = m.mask
	return [3]bool{before, afterSet, following}, indices, masks, m.bytep == &memory[1]
}
