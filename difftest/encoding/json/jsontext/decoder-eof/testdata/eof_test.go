package jsontext

import (
	"errors"
	"io"
	"testing"
)

type eofProbeReader struct{ next, errCode, calls int }

func (r *eofProbeReader) Read(p []byte) (int, error) {
	r.calls++
	if r.calls > 1 {
		return 0, io.EOF
	}
	n := 0
	if r.next >= 0 {
		p[0] = byte(r.next)
		n = 1
	}
	return n, []error{nil, io.EOF, io.ErrUnexpectedEOF}[r.errCode]
}

func TestGoLeanDecoderEOF(t *testing.T) {
	clean := func(b int) bool { return b < 0 || b == 9 || b == 10 || b == 13 || b == 32 }
	for buffered := -1; buffered < 256; buffered++ {
		for _, read := range [][2]int{{-1, -1}, {-1, 0}, {-1, 1}, {-1, 2}, {32, 0}, {32, 1}, {32, 2}, {'x', 0}, {'x', 1}, {'x', 2}} {
			for mode := range 4 {
				d := decoderState{}
				d.buf = []byte{'0'}
				d.prevEnd = 1
				if buffered >= 0 {
					d.buf = append(d.buf, byte(buffered))
				}
				r := eofProbeReader{next: read[0], errCode: read[1]}
				if read[1] >= 0 {
					d.rd = &r
				}
				trailing := !clean(buffered) || !clean(read[0])
				failed := !trailing && read[0] < 0 && read[1] == 2
				switch mode {
				case 0:
					if got := d.AtEOF(); got != (!trailing && !failed) {
						t.Fatalf("buffer %d read %v: AtEOF=%t", buffered, read, got)
					}
				case 1:
					err := d.CheckEOF()
					var syntax *SyntacticError
					var wrapped *ioError
					if trailing {
						if !errors.As(err, &syntax) {
							t.Fatalf("buffer %d read %v: expected syntax error, got %v", buffered, read, err)
						}
					} else if failed {
						if !errors.As(err, &wrapped) || !errors.Is(err, io.ErrUnexpectedEOF) {
							t.Fatalf("expected wrapped reader error, got %v", err)
						}
					} else if err != nil {
						t.Fatalf("buffer %d read %v: %v", buffered, read, err)
					}
				case 2, 3:
					// Start at a position separate from prevEnd so fetch may relocate it.
					d.buf = append([]byte{'0', 'x'}, d.buf[1:]...)
					d.prevEnd = 1
					d.baseOffset = 11
					want := int64(13)
					if clean(buffered) {
						if buffered >= 0 {
							want++
						}
						if read[0] == 32 {
							want++
						}
					}
					var wrapped *ioError
					if mode == 3 {
						err := d.checkEOF(2)
						var syntax *SyntacticError
						switch {
						case trailing:
							if !errors.As(err, &syntax) || syntax.ByteOffset != want {
								t.Fatalf("buffer %d read %v: expected syntax error at %d, got %v", buffered, read, want, err)
							}
						case failed:
							if !errors.As(err, &wrapped) || !errors.Is(err, io.ErrUnexpectedEOF) {
								t.Fatalf("expected wrapped reader error, got %v", err)
							}
						default:
							if err != nil {
								t.Fatalf("expected clean EOF, got %v", err)
							}
						}
						break
					}
					pos, err := d.consumeWhitespace(2)
					if d.offsetAt(pos) != want || trailing && err != nil || failed && !errors.As(err, &wrapped) ||
						!trailing && !failed && err != io.ErrUnexpectedEOF {
						t.Fatalf("buffer %d read %v: position %d error %v, expected position %d", buffered, read, d.offsetAt(pos), err, want)
					}
				}
				calls := 0
				if clean(buffered) && read[1] >= 0 {
					calls = 1
					if clean(read[0]) && (read[0] >= 0 || read[1] == 0) {
						calls = 2
					}
				}
				wantPrev := int64(1)
				if mode >= 2 {
					wantPrev = 12
				}
				if r.calls != calls || d.previousOffsetEnd() != wantPrev {
					t.Fatalf("buffer %d read %v: calls %d (want %d), previous offset %d", buffered, read, r.calls, calls, d.previousOffsetEnd())
				}
			}
		}
	}
	t.Log("2570 cases per decoder method passed")
}
