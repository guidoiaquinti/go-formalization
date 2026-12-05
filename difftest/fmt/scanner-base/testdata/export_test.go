package fmt

import (
	"io"
	"strings"
)

func GoLeanFmtScannerBase(verb rune, text, allowed string) (string, string, string) {
	capture := func(call func() string) (result string) {
		defer func() {
			if p := recover(); p != nil {
				if failure, ok := p.(scanError); ok {
					result = Sprintf("%x", failure.err.Error())
				} else {
					panic(p)
				}
			}
		}()
		return call()
	}
	var s ss
	accepted := capture(func() string { return Sprintf("%t", s.okVerb(verb, allowed, "type")) })
	base := capture(func() string {
		base, digits := s.getBase(verb)
		return Sprintf("%d,%s", base, digits)
	})
	reader := strings.NewReader(text)
	s.rs, s.argLimit = reader, hugeWid
	radix, digits, found := s.scanBasePrefix()
	remaining, err := io.ReadAll(reader)
	if err != nil {
		panic(err)
	}
	return accepted, base, Sprintf("%d,%s,%t,%x,%d,%x,%t", radix, digits, found, s.buf, s.count, remaining, s.atEOF)
}
