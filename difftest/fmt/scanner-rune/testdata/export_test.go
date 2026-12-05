package fmt

import (
	"errors"
	"io"
)

var goLeanReaderError = errors.New("scripted rune error")

type goLeanRuneReader struct {
	r              rune
	width          int
	err            error
	unreadErr      error
	reads, unreads int
}

func (r *goLeanRuneReader) ReadRune() (rune, int, error) {
	r.reads++
	return r.r, r.width, r.err
}

func (r *goLeanRuneReader) UnreadRune() error {
	r.unreads++
	return r.unreadErr
}

func GoLeanFmtScannerRune(count, limit, flags int, r rune, width, errorTag int, allowed string) []string {
	newState := func() (*ss, *goLeanRuneReader) {
		reader := &goLeanRuneReader{r: r, width: width, err: []error{nil, io.EOF, goLeanReaderError}[errorTag]}
		if flags&4 != 0 {
			reader.unreadErr = goLeanReaderError
		}
		s := &ss{rs: reader, buf: buffer{':'}, count: count, atEOF: flags&1 != 0,
			ssave: ssave{argLimit: limit, nlIsEnd: flags&2 != 0}}
		return s, reader
	}
	state := func(s *ss, reader *goLeanRuneReader) string {
		return Sprintf("%d,%t,%d,%d", s.count, s.atEOF, reader.reads, reader.unreads)
	}
	s, reader := newState()
	got, size, err := s.ReadRune()
	tag := -1
	switch err {
	case nil:
		tag = 0
	case io.EOF:
		tag = 1
	case goLeanReaderError:
		tag = 2
	}
	read := Sprintf("%d,%d,%d,%s", got, size, tag, state(s, reader))

	s, reader = newState()
	unread := state(s, reader)
	if err := s.UnreadRune(); err == nil {
		unread = state(s, reader)
	}

	capture := func(call func(s *ss) rune) (value rune, kind int, after string, token string) {
		s, reader := newState()
		defer func() {
			switch p := recover(); p {
			case nil:
			case scanError{goLeanReaderError}:
				kind = 1
			case scanError{io.ErrUnexpectedEOF}:
				kind = 2
			case io.EOF:
				kind = 3
			default:
				panic(p)
			}
			after = state(s, reader)
			token = Sprintf("%x", s.buf)
		}()
		value = call(s)
		return
	}
	get, getPanic, getState, _ := capture((*ss).getRune)
	must, mustPanic, mustState, _ := capture((*ss).mustReadRune)
	_, checkPanic, checkState, _ := capture(func(s *ss) rune { s.notEOF(); return 0 })
	outputs := []string{read, unread, Sprintf("%d,%d,%s", get, getPanic, getState),
		Sprintf("%d,%d,%s", must, mustPanic, mustState), Sprintf("%d,%s", checkPanic, checkState)}
	for _, call := range []func(*ss) bool{
		func(s *ss) bool { return s.consume(allowed, false) },
		func(s *ss) bool { return s.consume(allowed, true) },
		func(s *ss) bool { return s.peek(allowed) },
		func(s *ss) bool { return s.accept(allowed) },
	} {
		ok, kind, after, token := capture(func(s *ss) rune {
			if call(s) {
				return 1
			}
			return 0
		})
		outputs = append(outputs, Sprintf("%t,%d,%s,%s", ok != 0, kind, after, token))
	}
	return outputs
}
