package fmt

import (
	"io"
	"strconv"
	"strings"
)

func GoLeanFmtScanInteger(text string, verb rune, size int, signed bool) (result string) {
	s := ss{rs: strings.NewReader(text), ssave: ssave{argLimit: hugeWid}}
	defer func() {
		switch p := recover(); p {
		case nil:
		case io.EOF:
			result = "eof"
		default:
			failure, ok := p.(scanError)
			if !ok {
				panic(p)
			}
			if num, ok := failure.err.(*strconv.NumError); ok {
				status := 1
				if num.Err == strconv.ErrRange {
					status = 2
				} else if num.Err != strconv.ErrSyntax {
					panic(p)
				}
				result = Sprintf("%s,%d,%x", num.Func, status, num.Num)
			} else {
				result = Sprintf("message,%x", failure.err.Error())
			}
		}
	}()
	if signed {
		return strconv.FormatInt(s.scanInt(verb, size), 10)
	}
	return strconv.FormatUint(s.scanUint(verb, size), 10)
}
