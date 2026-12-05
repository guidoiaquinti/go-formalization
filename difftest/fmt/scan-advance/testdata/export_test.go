package fmt

import (
	"io"
	"strconv"
	"strings"
)

func GoLeanFmtScanAdvance(format, text string, limit int) (snapshot string) {
	reader := strings.NewReader(text)
	s := ss{rs: reader, ssave: ssave{argLimit: limit}}
	var n int
	defer func() {
		result := strconv.Itoa(n)
		if p := recover(); p != nil {
			failure, ok := p.(scanError)
			if !ok {
				panic(p)
			}
			result = "err:" + failure.err.Error()
		}
		unread, err := io.ReadAll(reader)
		if err != nil {
			panic(err)
		}
		snapshot = Sprintf("%s,%d,%x,%t", result, s.count, unread, s.atEOF)
	}()
	n = s.advance(format)
	return
}
