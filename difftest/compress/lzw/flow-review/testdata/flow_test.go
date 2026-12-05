package lzw

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"testing"
)

var reviewCodeFailure = errors.New("review code error")
var reviewByteFailure = errors.New("review byte error")

type reviewFlowSink struct {
	bytes    []byte
	failByte bool
	flushes  int
}

func (*reviewFlowSink) Write(p []byte) (int, error) { return len(p), nil }
func (s *reviewFlowSink) WriteByte(b byte) error {
	s.bytes = append(s.bytes, b)
	if s.failByte {
		return reviewByteFailure
	}
	return nil
}
func (s *reviewFlowSink) Flush() error {
	s.flushes++
	return nil
}

func reviewCodeReader(codes ...uint16) (*Reader, *int) {
	r := newReader(nil, LSB, 2)
	consumed := 0
	r.read = func(*Reader) (uint16, error) {
		if consumed == len(codes) {
			return 0, reviewCodeFailure
		}
		code := codes[consumed]
		consumed++
		return code, nil
	}
	return r, &consumed
}

func TestGoLeanLZWFlowReview(t *testing.T) {
	t.Run("reader forward code, clear and pending read", func(t *testing.T) {
		r, consumed := reviewCodeReader(1, 6, 4, 2, 5)
		var got [2]byte
		n, err := r.Read(got[:])
		if n != 2 || err != nil || got != [2]byte{1, 1} ||
			!bytes.Equal(r.toRead, []byte{1, 2}) || r.err != io.EOF ||
			r.hi != 6 || r.last != 2 || r.width != 3 || *consumed != 5 {
			t.Fatalf("read returned %x %d %v, unread=%x code state=(%d,%d,%d) consumed=%d", got, n, err, r.toRead, r.hi, r.last, r.width, *consumed)
		}
		n, err = r.Read(got[:])
		if n != 2 || err != nil || got != [2]byte{1, 2} {
			t.Fatalf("pending output should precede EOF: %x %d %v", got, n, err)
		}
		n, err = r.Read(got[:])
		if n != 0 || err != io.EOF {
			t.Fatalf("drained reader returned %d %v", n, err)
		}
	})
	t.Run("reader clears last code before EOF", func(t *testing.T) {
		r, consumed := reviewCodeReader(1, 4, 5)
		r.decode()
		if r.err != io.EOF || r.width != 3 || r.hi != 5 || r.last != decoderInvalidCode ||
			r.o != 0 || !bytes.Equal(r.toRead, []byte{1}) || *consumed != 3 {
			t.Fatalf("decode got width=%d hi=%d last=%d output=%x err=%v consumed=%d", r.width, r.hi, r.last, r.toRead, r.err, *consumed)
		}
	})
	t.Run("reader width transition and flush on error", func(t *testing.T) {
		r, _ := reviewCodeReader(0, 1, 2)
		r.decode()
		if r.err != reviewCodeFailure || r.width != 4 || r.hi != 8 || r.overflow != 16 ||
			r.o != 0 || !bytes.Equal(r.toRead, []byte{0, 1, 2}) {
			t.Fatalf("decode got width=%d hi=%d overflow=%d output=%x err=%v", r.width, r.hi, r.overflow, r.toRead, r.err)
		}
	})
	t.Run("writer delays matched code and advances width before EOF", func(t *testing.T) {
		sink := &reviewFlowSink{}
		w := newWriter(sink, LSB, 2)
		var seen [][2]uint32
		w.write = func(s *Writer, code uint32) error {
			seen = append(seen, [2]uint32{uint32(s.width), code})
			return nil
		}
		if n, err := w.Write([]byte{1, 2, 1, 2}); n != 4 || err != nil || w.savedCode != 6 ||
			!slices.Equal(seen, [][2]uint32{{3, 4}, {3, 1}, {3, 2}}) {
			t.Fatalf("Write returned %d %v, deferred=%d writes=%v", n, err, w.savedCode, seen)
		}
		if err := w.Close(); err != nil || sink.flushes != 1 || w.err != errClosed ||
			!slices.Equal(seen, [][2]uint32{{3, 4}, {3, 1}, {3, 2}, {3, 6}, {4, 5}}) {
			t.Fatalf("Close returned %v, flushes=%d, writes=%v", err, sink.flushes, seen)
		}
	})
	t.Run("code saturation retains state on clear failure", func(t *testing.T) {
		w := newWriter(nil, LSB, 2)
		w.hi, w.width, w.overflow, w.table[17] = 4094, 12, 4096, 0x1234
		calls := 0
		w.write = func(s *Writer, code uint32) error {
			calls++
			if code != 4 || s.width != 12 {
				t.Fatalf("clear emitted with wrong code or width: %d / %d", code, s.width)
			}
			if calls == 1 {
				return reviewCodeFailure
			}
			return nil
		}
		if err := w.incHi(); err != reviewCodeFailure || w.hi != 4095 || w.table[17] != 0x1234 {
			t.Fatalf("failed clear returned %v, hi=%d, dictionary=%x", err, w.hi, w.table[17])
		}
		w.hi = 4094
		if err := w.incHi(); err != errOutOfCodes || w.hi != 5 || w.width != 3 || w.overflow != 8 || w.table[17] != 0 {
			t.Fatalf("successful clear returned %v, hi=%d, width=%d, overflow=%d", err, w.hi, w.width, w.overflow)
		}
	})
	t.Run("close stops after a failed EOF or final byte", func(t *testing.T) {
		for _, failEOF := range []bool{true, false} {
			sink := &reviewFlowSink{failByte: !failEOF}
			w := newWriter(sink, MSB, 2)
			w.bits, w.nBits = 0xa0000000, 3
			var codes []uint32
			w.write = func(_ *Writer, code uint32) error {
				codes = append(codes, code)
				if code == 5 && failEOF {
					return reviewCodeFailure
				}
				return nil
			}
			wantError, wantBits, wantBytes := reviewByteFailure, uint32(0xa0), []byte{0xa0}
			if failEOF {
				wantError, wantBits, wantBytes = reviewCodeFailure, 0xa0000000, nil
			}
			if err := w.Close(); err != wantError || w.bits != wantBits || w.err != errClosed ||
				!slices.Equal(codes, []uint32{4, 5}) || !slices.Equal(sink.bytes, wantBytes) || sink.flushes != 0 {
				t.Fatalf("failEOF=%t: Close returned %v, bits=%#x, codes=%v, bytes=%x, flushes=%d",
					failEOF, err, w.bits, codes, sink.bytes, sink.flushes)
			}
			if err := w.Close(); err != nil || len(codes) != 2 || len(sink.bytes) != len(wantBytes) || sink.flushes != 0 {
				t.Fatalf("failEOF=%t: second Close performed work or returned %v", failEOF, err)
			}
		}
	})
	t.Run("writer opening clear failure is nonsticky", func(t *testing.T) {
		for failAt := range 2 {
			w := newWriter(nil, LSB, 2)
			var codes []uint32
			w.write = func(_ *Writer, code uint32) error {
				codes = append(codes, code)
				if len(codes) == failAt+1 {
					return reviewCodeFailure
				}
				return nil
			}
			if n, err := w.Write([]byte{1, 2}); n != 0 || err != reviewCodeFailure {
				t.Fatalf("failAt=%d: Write returned %d, %v", failAt, n, err)
			}
			if n, err := w.Write([]byte{3}); failAt == 0 {
				if n != 1 || err != nil || w.savedCode != 3 || !slices.Equal(codes, []uint32{4, 4}) {
					t.Fatalf("opening clear retry returned %d, %v, saved=%d, codes=%v", n, err, w.savedCode, codes)
				}
			} else if n != 0 || err != reviewCodeFailure || !slices.Equal(codes, []uint32{4, 1}) {
				t.Fatalf("sticky write retry returned %d, %v, codes=%v", n, err, codes)
			}
		}
	})
}
