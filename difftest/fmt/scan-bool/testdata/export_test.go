package fmt

import (
	"io"
	"strings"
)

func GoLeanFmtScanBool(text string, verb rune) (result string) {
	reader := strings.NewReader(text)
	s := ss{rs: reader, ssave: ssave{argLimit: hugeWid, nlIsSpace: true}}
	var value bool
	defer func() {
		tag := 0
		switch p := recover(); p {
		case nil:
		case io.EOF:
			tag = 1
		case scanError{errBool}:
			tag = 3
		default:
			failure, ok := p.(scanError)
			if !ok || failure.err.Error() != "bad verb '%"+string(verb)+"' for boolean" {
				panic(p)
			}
			tag = 2
		}
		remaining, err := io.ReadAll(reader)
		if err != nil {
			panic(err)
		}
		result = Sprintf("%d,%t,%d,%x,%x,%t", tag, value, s.count, s.buf, remaining, s.atEOF)
	}()
	value = s.scanBool(verb)
	return
}
