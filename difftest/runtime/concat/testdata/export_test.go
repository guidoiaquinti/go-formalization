package runtime

import "unsafe"

func GoLeanConcat(mode int, scratch bool, a []string) (out string, storage int, cleared bool) {
	var tmp *tmpBuf
	if scratch {
		tmp = new(tmpBuf)
		for i := range tmp {
			tmp[i] = 0x89
		}
	}
	var s string
	var b []byte
	switch mode {
	case 0:
		s = concatstrings(tmp, a)
	case 5:
		b = concatbytes(tmp, a)
	case 1:
		s = concatstring2(tmp, a[0], a[1])
	case 2:
		s = concatstring3(tmp, a[0], a[1], a[2])
	case 3:
		s = concatstring4(tmp, a[0], a[1], a[2], a[3])
	case 4:
		s = concatstring5(tmp, a[0], a[1], a[2], a[3], a[4])
	case 6:
		b = concatbyte2(tmp, a[0], a[1])
	case 7:
		b = concatbyte3(tmp, a[0], a[1], a[2])
	case 8:
		b = concatbyte4(tmp, a[0], a[1], a[2], a[3])
	case 9:
		b = concatbyte5(tmp, a[0], a[1], a[2], a[3], a[4])
	}
	if mode >= 5 && b == nil {
		panic("nil concatenated byte slice")
	}
	d := unsafe.StringData(s)
	if mode >= 5 {
		d = unsafe.SliceData(b)
	}
	length := len(s) + len(b)
	if length != 0 && tmp != nil && d == &tmp[0] {
		storage = 2
		// len=32 leaves no suffix, but scratch-clearing is directly observable
		// in every shorter fixture.
		cleared = mode >= 5
	} else if length != 0 {
		storage = 3
		for _, x := range a {
			if len(x) != 0 && d == unsafe.StringData(x) {
				storage = 1
			}
		}
	}
	if tmp != nil {
		start, want := 0, byte(0x89)
		if storage == 2 {
			start = length
			if cleared {
				want = 0
			}
		}
		for _, x := range tmp[start:] {
			if x != want {
				panic("unexpected scratch contents")
			}
		}
	}
	if mode >= 5 {
		return string(b), storage, cleared
	}
	// The scratch fixture promises no escape for the result. Return a copy.
	return string(append([]byte(nil), s...)), storage, cleared
}
