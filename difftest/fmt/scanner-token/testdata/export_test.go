package fmt

import (
	"io"
	"strings"
)

func GoLeanFmtScannerToken(text string, limit, flags, mode int, public bool) (snapshot string) {
	reader := strings.NewReader(text)
	s := ss{rs: reader, buf: buffer{':'}, atEOF: flags&8 != 0,
		ssave: ssave{argLimit: limit, nlIsSpace: flags&2 != 0, nlIsEnd: flags&4 != 0}}
	var predicate func(rune) bool
	switch mode {
	case 1:
		predicate = func(r rune) bool { return '0' <= r && r <= '9' }
	case 2:
		predicate = func(rune) bool { return true }
	case 3:
		predicate = func(r rune) bool { return r == '\uFFFD' }
	}
	var err error
	defer func() {
		if p := recover(); p != nil {
			failure, ok := p.(scanError)
			if !ok || public {
				panic(p)
			}
			err = failure.err
		}
		if err != nil && err.Error() != "unexpected newline" {
			panic(err)
		}
		remaining, readErr := io.ReadAll(reader)
		if readErr != nil {
			panic(readErr)
		}
		snapshot = Sprintf("%t,%d,%x,%x,%t", err != nil, s.count, s.buf, remaining, s.atEOF)
	}()
	var got []byte
	if public {
		got, err = s.Token(flags&1 != 0, predicate)
	} else {
		if predicate == nil {
			predicate = notSpace
		}
		got = s.token(flags&1 != 0, predicate)
	}
	if (err != nil && got != nil) || (err == nil && string(got) != string(s.buf)) {
		panic("token return disagrees with scanner state")
	}
	return
}
