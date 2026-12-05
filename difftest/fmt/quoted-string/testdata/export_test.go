package fmt

import (
	"io"
	"strconv"
	"strings"
)

func GoLeanFmtQuotedString(text string, limit int, retain bool) (snapshot string) {
	reader := strings.NewReader(text)
	s := ss{rs: reader, ssave: ssave{argLimit: limit}}
	if retain {
		s.buf = buffer{':'}
	}
	var result string
	defer func() {
		tag := 0
		switch p := recover(); p {
		case nil:
		case io.EOF:
			tag = 1
		case scanError{io.ErrUnexpectedEOF}:
			tag = 2
		case scanError{strconv.ErrSyntax}:
			tag = 4
		default:
			failure, ok := p.(scanError)
			if !ok || failure.err.Error() != "expected quoted string" {
				panic(p)
			}
			tag = 3
		}
		unread, err := io.ReadAll(reader)
		if err != nil {
			panic(err)
		}
		snapshot = Sprintf("%d,%x,%x,%d,%x,%t", tag, result, s.buf, s.count, unread, s.atEOF)
	}()
	result = s.quotedString()
	return
}
