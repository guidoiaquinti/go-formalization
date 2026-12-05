package fmt

import (
	"io"
	"strings"
)

func GoLeanFmtScanHex(text string, limit int, retain, whole bool) (snapshot string) {
	reader := strings.NewReader(text)
	s := ss{rs: reader, ssave: ssave{argLimit: limit}}
	if retain {
		s.buf = buffer{':'}
	}
	var b byte
	var valid bool
	defer func() {
		tag := 0
		switch p := recover(); p {
		case nil:
		case io.EOF:
			tag = 1
		case scanError{io.ErrUnexpectedEOF}:
			tag = 2
		default:
			failure, ok := p.(scanError)
			if !ok {
				panic(p)
			}
			switch failure.err.Error() {
			case "illegal hex digit":
				tag = 3
			case "no hex data for %x string":
				tag = 4
			default:
				panic(p)
			}
		}
		unread, err := io.ReadAll(reader)
		if err != nil {
			panic(err)
		}
		if whole {
			snapshot = Sprintf("%d,%x,%d,%x,%t", tag, s.buf, s.count, unread, s.atEOF)
		} else {
			snapshot = Sprintf("%d,%d,%t,%d,%x,%t", tag, b, valid, s.count, unread, s.atEOF)
		}
	}()
	if whole {
		if got := s.hexString(); got != string(s.buf) {
			panic("hexString result differs from the token buffer")
		}
	} else {
		b, valid = s.hexByte()
	}
	return
}
