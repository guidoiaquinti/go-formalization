package fmt

import (
	"io"
	"strings"
)

func GoLeanFmtFloatToken(text string, limit int, eof bool) string {
	reader := strings.NewReader(text)
	s := ss{rs: reader, buf: buffer{':'}, atEOF: eof, ssave: ssave{argLimit: limit}}
	token := s.floatToken()
	if token != string(s.buf) {
		panic("floatToken result differs from the token buffer")
	}
	remaining, err := io.ReadAll(reader)
	if err != nil {
		panic(err)
	}
	return Sprintf("%x,%d,%x,%t", token, s.count, remaining, s.atEOF)
}

func GoLeanFmtComplexTokens(text string, limit int, eof bool) (snapshot string) {
	reader := strings.NewReader(text)
	s := ss{rs: reader, buf: buffer{':'}, atEOF: eof, ssave: ssave{argLimit: limit}}
	var real, imag string
	defer func() {
		failed := false
		if p := recover(); p != nil {
			if p != (scanError{errComplex}) {
				panic(p)
			}
			failed = true
		}
		remaining, err := io.ReadAll(reader)
		if err != nil {
			panic(err)
		}
		snapshot = Sprintf("%t,%x,%x,%x,%d,%x,%t", failed, real, imag, s.buf, s.count, remaining, s.atEOF)
	}()
	real, imag = s.complexTokens()
	return
}
