package fmt

import (
	"io"
	"strings"
)

func GoLeanFmtScanCharacter(text string, width, limit int) (result string) {
	reader := strings.NewReader(text)
	s := ss{rs: reader, ssave: ssave{argLimit: limit}}
	var value int64
	defer func() {
		tag, message := 0, ""
		switch p := recover(); p {
		case nil:
		case io.EOF:
			tag = 1
		default:
			failure, ok := p.(scanError)
			if !ok {
				panic(p)
			}
			tag, message = 2, failure.err.Error()
		}
		remaining, err := io.ReadAll(reader)
		if err != nil {
			panic(err)
		}
		result = Sprintf("%d,%d,%x,%d,%t,%x", tag, value, message, s.count, s.atEOF, remaining)
	}()
	value = s.scanRune(width)
	return
}
