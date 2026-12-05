package fmt

import "strconv"

func GoLeanFmtReset(old, replacement, flags, width, precision int, scratch [68]byte) (string, bool) {
	first := buffer{17, 19}
	second := buffer{23, 29}
	buffers := []*buffer{nil, &first, &second}
	f := fmt{buf: buffers[old], wid: width, prec: precision, intbuf: scratch, fmtFlags: fmtFlags{
		widPresent: flags&1 != 0, precPresent: flags&2 != 0, minus: flags&4 != 0,
		plus: flags&8 != 0, sharp: flags&16 != 0, space: flags&32 != 0,
		zero: flags&64 != 0, plusV: flags&128 != 0, sharpV: flags&256 != 0,
	}}
	snapshot := func(state fmt) string {
		id := -1
		for i, candidate := range buffers {
			if state.buf == candidate {
				id = i
			}
		}
		mask := 0
		for i, bit := range []bool{state.widPresent, state.precPresent, state.minus, state.plus,
			state.sharp, state.space, state.zero, state.plusV, state.sharpV} {
			if bit {
				mask |= 1 << i
			}
		}
		result := strconv.AppendInt(nil, int64(id), 10)
		for _, field := range []int{mask, state.wid, state.prec} {
			result = strconv.AppendInt(append(result, ','), int64(field), 10)
		}
		for _, b := range state.intbuf {
			result = strconv.AppendUint(append(result, ','), uint64(b), 10)
		}
		return string(result)
	}
	cleared, initialized := f, f
	cleared.clearflags()
	initialized.init(buffers[replacement])
	unchanged := string(first) == "\x11\x13" && string(second) == "\x17\x1d"
	return snapshot(cleared) + "|" + snapshot(initialized), unchanged
}
