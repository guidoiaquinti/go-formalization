package fmt

import (
	"io"
	"strings"
)

func GoLeanFmtScanNumber(text, allowed, token string, limit int, have bool) (result string) {
	reader := strings.NewReader(text)
	s := ss{rs: reader, buf: buffer(token), ssave: ssave{argLimit: limit}}
	defer func() {
		tag := 0
		switch p := recover(); p {
		case nil:
		case io.EOF:
			tag = 1
		default:
			failure, ok := p.(scanError)
			if !ok || failure.err.Error() != "expected integer" {
				panic(p)
			}
			tag = 2
		}
		remaining, err := io.ReadAll(reader)
		if err != nil {
			panic(err)
		}
		result = Sprintf("%d,%d,%x,%x,%t", tag, s.count, s.buf, remaining, s.atEOF)
	}()
	if got := s.scanNumber(allowed, have); got != string(s.buf) {
		panic("scanNumber result differs from the token buffer")
	}
	return
}
