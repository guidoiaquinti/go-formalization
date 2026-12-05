package fmt

import (
	"io"
	"strings"
	"sync"
)

type goLeanByteReader struct{ io.Reader }

func GoLeanFmtScannerLifecycle(flags, count, limit, width, length, capacity int) (string, bool) {
	old := ssave{validSave: flags&8 != 0, nlIsSpace: flags&16 != 0, nlIsEnd: flags&32 != 0,
		argLimit: limit - 1, limit: limit, maxWid: width}
	initialReader := strings.NewReader("old")
	cached := &ss{ssave: old, rs: initialReader, count: count, atEOF: flags&64 != 0,
		buf: make(buffer, length, capacity)}
	for i := range cached.buf {
		cached.buf[i] = 37
	}
	// The named overlay test runs serially. Give newScanState a known cached
	// state without relying on whether sync.Pool has retained a prior object.
	fresh := func() any { return new(ss) }
	ssFree = sync.Pool{New: func() any { return cached }}
	defer func() { ssFree = sync.Pool{New: fresh} }()
	direct := strings.NewReader("new")
	wrapped := &goLeanByteReader{Reader: direct}
	var reader io.Reader = wrapped
	if flags&4 != 0 {
		reader = direct
	}
	s, saved := newScanState(reader, flags&1 != 0, flags&2 != 0)
	fields := func(s *ss) string {
		kind := -1
		switch r := s.rs.(type) {
		case nil:
			kind = 0
		case *strings.Reader:
			if r == direct {
				kind = 1
			}
		case *readRune:
			if r.reader == wrapped && r.peekRune == -1 && r.pending == 0 {
				kind = 2
			}
		}
		return Sprintf("%t,%t,%t,%d,%d,%d,%d,%t,%d,%d,%d", s.validSave, s.nlIsSpace,
			s.nlIsEnd, s.argLimit, s.limit, s.maxWid, s.count, s.atEOF, kind, len(s.buf), cap(s.buf))
	}
	before := fields(s)
	// Release the state whose saved fields are represented in this case.
	s.free(old)
	after := fields(s)
	intact := s == cached && saved == (ssave{})
	for _, b := range s.buf[:length] {
		intact = intact && b == 37
	}
	return before + "|" + after, intact
}
