package fmt

import (
	"io"
	"math"
	"strconv"
	"strings"
)

func goLeanComplexScanner(text string, limit int) *ss {
	return &ss{rs: strings.NewReader(text), ssave: ssave{argLimit: limit, nlIsSpace: true}}
}

func GoLeanFmtComplexInputs(text string, limit int) (real, imag string) {
	s := goLeanComplexScanner(text, limit)
	defer func() {
		if p := recover(); p != nil && p != io.EOF && p != (scanError{errComplex}) {
			panic(p)
		}
	}()
	s.SkipSpace()
	s.notEOF()
	return s.complexTokens()
}

func GoLeanFmtScanComplex(text string, limit int, verb rune, size int) (result string) {
	s := goLeanComplexScanner(text, limit)
	defer func() {
		switch p := recover(); p {
		case nil:
		case io.EOF:
			result = "eof"
		case scanError{errComplex}:
			result = "syntax"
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
			} else if message := "bad verb '%" + string(verb) + "' for complex"; failure.err.Error() == message {
				result = Sprintf("verb,%x", message)
			} else {
				panic(p)
			}
		}
	}()
	value := s.scanComplex(verb, size)
	return Sprintf("%d,%d", math.Float64bits(real(value)), math.Float64bits(imag(value)))
}
