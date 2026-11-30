package runtime

import "unsafe"

type GoLeanRuntimeRuneReceipt struct {
	Count     int
	Rune      rune
	Next      uint
	Runes     []rune
	Scratch   bool
	Packet    string
	Converted string
}

func GoLeanRuntimeRunes(mode, capacity int, offset uint, value int64, scratch bool, data string, runes []rune) (r GoLeanRuntimeRuneReceipt) {
	switch mode {
	case 0:
		r.Count = countrunes(data)
		r.Rune, r.Next = decoderune(data, offset)
		var buf *[tmpStringBufSize]rune
		if scratch {
			buf = new([tmpStringBufSize]rune)
			for i := range buf {
				buf[i] = 0xa3
			}
		}
		a := stringtoslicerune(buf, data)
		if a == nil {
			panic("nil string-to-rune slice")
		}
		r.Scratch = buf != nil && unsafe.SliceData(a) == &buf[0]
		if buf != nil {
			start, want := 0, rune(0xa3)
			if r.Scratch {
				start, want = len(a), 0
			}
			for _, v := range buf[start:] {
				if v != want {
					panic("incorrect rune scratch suffix")
				}
			}
		}
		r.Runes = append([]rune(nil), a...)
	case 1:
		var buf *[4]byte
		if scratch {
			buf = &[4]byte{0xa3, 0xa3, 0xa3, 0xa3}
		}
		s := intstring(buf, value)
		if buf != nil {
			if unsafe.StringData(s) != &buf[0] {
				panic("intstring did not use provided scratch")
			}
			for _, b := range buf[len(s):] {
				if b != 0xa3 {
					panic("intstring touched scratch suffix")
				}
			}
		}
		r.Converted = string(append([]byte(nil), s...))
		var dst [8]byte
		for i := range dst {
			dst[i] = 0xa3
		}
		count := encoderune(dst[:capacity], rune(value))
		if count > capacity {
			panic("encoding reported more than the visible destination")
		}
		for _, b := range dst[count:] {
			if b != 0xa3 {
				panic("encoderune touched bytes outside its prefix")
			}
		}
		r.Packet = string(dst[:count])
	case 2:
		var buf *tmpBuf
		if scratch {
			buf = new(tmpBuf)
			for i := range buf {
				buf[i] = 0xa3
			}
		}
		s := slicerunetostring(buf, runes)
		r.Scratch = len(s) != 0 && buf != nil && unsafe.StringData(s) == &buf[0]
		if buf != nil {
			start := 0
			if r.Scratch {
				start = len(s)
			}
			for _, b := range buf[start:] {
				if b != 0xa3 {
					panic("rune-to-string conversion touched scratch suffix")
				}
			}
		}
		r.Converted = string(append([]byte(nil), s...))
	}
	return
}
