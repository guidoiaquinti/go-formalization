package fmt

import (
	"io"
	"strings"
)

func GoLeanFmtConvertString(text string, verb rune, limit int) (result string) {
	s := ss{rs: strings.NewReader(text), ssave: ssave{argLimit: limit}}
	defer func() {
		switch p := recover(); p {
		case nil:
		case io.EOF:
			result = Sprintf("err,%x", io.EOF.Error())
		default:
			failure, ok := p.(scanError)
			if !ok {
				panic(p)
			}
			result = Sprintf("err,%x", failure.err.Error())
		}
	}()
	return Sprintf("ok,%x", s.convertString(verb))
}
