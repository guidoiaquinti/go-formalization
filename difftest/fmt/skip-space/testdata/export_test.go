package fmt

import (
	"io"
	"strings"
)

func GoLeanFmtSkipSpace(text string, limit, flags int) (result string) {
	reader := strings.NewReader(text)
	s := ss{rs: reader, atEOF: flags&4 != 0,
		ssave: ssave{argLimit: limit, nlIsSpace: flags&1 != 0, nlIsEnd: flags&2 != 0}}
	defer func() {
		failed := false
		if p := recover(); p != nil {
			failure, ok := p.(scanError)
			if !ok || failure.err.Error() != "unexpected newline" {
				panic(p)
			}
			failed = true
		}
		remaining, err := io.ReadAll(reader)
		if err != nil {
			panic(err)
		}
		result = Sprintf("%t,%d,%x,%t", failed, s.count, remaining, s.atEOF)
	}()
	s.SkipSpace()
	return
}

func GoLeanFmtScanPercent(text string, limit, flags int) (result string) {
	reader := strings.NewReader(text)
	s := ss{rs: reader, buf: buffer{':'}, atEOF: flags&4 != 0,
		ssave: ssave{argLimit: limit, nlIsSpace: flags&1 != 0, nlIsEnd: flags&2 != 0}}
	defer func() {
		tag := 0
		switch p := recover(); p {
		case nil:
		case io.EOF:
			tag = 1
		default:
			failure, ok := p.(scanError)
			if !ok {
				panic(p)
			}
			switch failure.err.Error() {
			case "unexpected newline":
				tag = 2
			case "missing literal %":
				tag = 3
			default:
				panic(p)
			}
		}
		remaining, err := io.ReadAll(reader)
		if err != nil {
			panic(err)
		}
		result = Sprintf("%d,%d,%x,%t,%x", tag, s.count, remaining, s.atEOF, s.buf)
	}()
	s.scanPercent()
	return
}
