package runtime

import (
	"internal/goarch"
	"unsafe"
)

var goleanTemporaryByteString = slicebytetostringtmp

func GoLeanByteString(mode int, scratch bool, input []byte) (text string, storage int, cleared bool) {
	var tmp *tmpBuf
	if scratch {
		tmp = new(tmpBuf)
		for i := range tmp {
			tmp[i] = 0xa3
		}
	}
	switch mode {
	case 0:
		s := slicebytetostring(tmp, unsafe.SliceData(input), len(input))
		if len(s) != 0 {
			pointer := unsafe.StringData(s)
			switch {
			case len(input) == 1:
				expected := unsafe.Pointer(&staticuint64s[input[0]])
				if goarch.BigEndian {
					expected = unsafe.Add(expected, 7)
				}
				if unsafe.Pointer(pointer) != expected {
					panic("single-byte conversion did not use the static table")
				}
				storage = 1
			case tmp != nil && pointer == &tmp[0]:
				storage = 2
			case pointer == unsafe.SliceData(input):
				panic("copying conversion aliased its input")
			default:
				storage = 3
			}
		}
		text = string(append([]byte(nil), s...))
	case 1:
		s := goleanTemporaryByteString(unsafe.SliceData(input), len(input))
		if len(s) != 0 {
			if unsafe.StringData(s) != unsafe.SliceData(input) {
				panic("temporary conversion did not alias its input")
			}
			storage = 4
		}
		text = string(append([]byte(nil), s...))
	case 2:
		s := string(input)
		b := stringtoslicebyte(tmp, s)
		if b == nil {
			panic("string-to-byte conversion returned nil")
		}
		if len(b) != 0 {
			storage = 3
		}
		if tmp != nil && unsafe.SliceData(b) == &tmp[0] {
			if cap(b) != len(tmp) {
				panic("unexpected scratch slice capacity")
			}
			storage, cleared = 2, true
		}
		if len(b) > 0 && unsafe.StringData(s) == unsafe.SliceData(b) {
			panic("writable byte slice aliased the source string")
		}
		text = string(b)
	default:
		panic("invalid conversion mode")
	}
	if tmp != nil {
		start, want := 0, byte(0xa3)
		if storage == 2 {
			start = len(input)
			if cleared {
				want = 0
			}
		}
		for _, b := range tmp[start:] {
			if b != want {
				panic("unexpected scratch suffix")
			}
		}
	}
	return
}
