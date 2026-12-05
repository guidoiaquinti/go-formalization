package io_test

import (
	"errors"
	"io"
	"testing"
)

func TestGoLeanPipeSetup(t *testing.T) {
	r1, w1 := io.Pipe()
	defer r1.Close()
	defer w1.Close()
	r2, w2 := io.Pipe()
	defer r2.Close()
	defer w2.Close()
	if !io.GoLeanPipeSetupMatches(r1, w1, nil) || !io.GoLeanPipeSetupMatches(r2, w2, r1) {
		t.Fatal("Pipe did not initialize fresh unbuffered channels and shared open state")
	}
}

func TestGoLeanPipeReaderClose(t *testing.T) {
	readError := errors.New("fixture reader error")
	writeError := errors.New("fixture writer error")
	for mask := range 4 {
		r, w := io.Pipe()
		want := io.ErrClosedPipe
		if mask&1 != 0 {
			if err := r.CloseWithError(readError); err != nil {
				t.Fatal(err)
			}
			want = readError
		}
		if mask&2 != 0 {
			if err := w.CloseWithError(writeError); err != nil {
				t.Fatal(err)
			}
			want = io.ErrClosedPipe
		}
		for range 2 {
			if err := r.Close(); err != nil {
				t.Fatalf("profile %d: Close = %v", mask, err)
			}
			if n, err := w.Write([]byte{1}); n != 0 || err != want {
				t.Fatalf("profile %d: Write = (%d, %v), want (0, %v)", mask, n, err, want)
			}
			if n, err := r.Read(make([]byte, 1)); n != 0 || err != io.ErrClosedPipe {
				t.Fatalf("profile %d: Read = (%d, %v), want closed pipe", mask, n, err)
			}
		}
		w.Close()
	}
}

func TestGoLeanPipeWriterClose(t *testing.T) {
	readerError := errors.New("fixture reader error")
	priorError := errors.New("prior writer error")
	closeError := errors.New("new writer error")
	for mode := range 3 {
		for mask := range 4 {
			r, w := io.Pipe()
			want := io.EOF
			if mode == 1 {
				want = closeError
			}
			if mask&2 != 0 {
				w.CloseWithError(priorError)
				want = priorError
			}
			if mask&1 != 0 {
				r.CloseWithError(readerError)
				want = io.ErrClosedPipe
			}
			for range 2 {
				var err error
				switch mode {
				case 0:
					err = w.Close()
				case 1:
					err = w.CloseWithError(closeError)
				case 2:
					err = w.CloseWithError(nil)
				}
				if err != nil {
					t.Fatalf("mode %d prior %d: Close = %v", mode, mask, err)
				}
				if n, err := r.Read(make([]byte, 1)); n != 0 || err != want {
					t.Fatalf("mode %d prior %d: Read = (%d, %v), want (0, %v)", mode, mask, n, err, want)
				}
				if n, err := w.Write([]byte{1}); n != 0 || err != io.ErrClosedPipe {
					t.Fatalf("mode %d prior %d: Write = (%d, %v), want closed pipe", mode, mask, n, err)
				}
			}
			r.Close()
		}
	}
}

func TestGoLeanPipeReaderCloseWithError(t *testing.T) {
	readerError := errors.New("prior reader error")
	writerError := errors.New("prior writer error")
	closeError := errors.New("new reader error")
	for _, supplied := range []error{closeError, nil} {
		for mask := range 4 {
			r, w := io.Pipe()
			want := supplied
			if want == nil {
				want = io.ErrClosedPipe
			}
			if mask&1 != 0 {
				r.CloseWithError(readerError)
				want = readerError
			}
			if mask&2 != 0 {
				w.CloseWithError(writerError)
				want = io.ErrClosedPipe
			}
			for range 2 {
				if err := r.CloseWithError(supplied); err != nil {
					t.Fatalf("prior=%d supplied=%v: CloseWithError=%v", mask, supplied, err)
				}
				if n, err := w.Write([]byte{1}); n != 0 || err != want {
					t.Fatalf("prior=%d supplied=%v: Write=(%d, %v), want (0, %v)", mask, supplied, n, err, want)
				}
				if n, err := r.Read(make([]byte, 1)); n != 0 || err != io.ErrClosedPipe {
					t.Fatalf("prior=%d supplied=%v: Read=(%d, %v), want closed pipe", mask, supplied, n, err)
				}
			}
			w.Close()
		}
	}
}

type goLeanTypedNilError struct{}

func (*goLeanTypedNilError) Error() string { return "fixture typed nil" }

func TestGoLeanOnceErrorStore(t *testing.T) {
	var typedNil *goLeanTypedNilError
	errors := []error{nil, errors.New("first"), errors.New("second"), typedNil}
	for i, first := range errors {
		for j, next := range errors {
			want := first
			if want == nil {
				want = next
			}
			if stored, final := io.GoLeanOnceErrorStore(first, next); stored != first || final != want {
				t.Fatalf("first=%d next=%d: stored=%v final=%v, want %v and %v", i, j, stored, final, first, want)
			}
		}
	}
}

func TestGoLeanLoadAndCloseErrors(t *testing.T) {
	var typedNil *goLeanTypedNilError
	choices := []error{nil, errors.New("first"), errors.New("second"), typedNil}
	for i, reader := range choices {
		if first, next := io.GoLeanLoadOnceError(reader); first != reader || next != reader {
			t.Fatalf("slot=%d: Load returned %v then %v, want %v twice", i, first, next, reader)
		}
		for j, writer := range choices {
			wantRead, wantWrite := io.ErrClosedPipe, io.ErrClosedPipe
			if reader == nil && writer != nil {
				wantRead = writer
			}
			if writer == nil && reader != nil {
				wantWrite = reader
			}
			gotRead, gotWrite := io.GoLeanPipeCloseErrors(reader, writer)
			if gotRead != wantRead || gotWrite != wantWrite {
				t.Fatalf("reader=%d writer=%d: got (%v, %v), want (%v, %v)", i, j, gotRead, gotWrite, wantRead, wantWrite)
			}
		}
	}
}

func TestGoLeanPrivatePipeClose(t *testing.T) {
	var typedNil *goLeanTypedNilError
	choices := []error{nil, errors.New("first"), errors.New("second"), typedNil}
	other := errors.New("second close")
	for _, writeSide := range []bool{false, true} {
		for _, reader := range choices {
			for _, writer := range choices {
				for _, failure := range choices {
					wantRead, wantWrite := reader, writer
					if writeSide && writer == nil {
						wantWrite = failure
						if failure == nil {
							wantWrite = io.EOF
						}
					}
					if !writeSide && reader == nil {
						wantRead = failure
						if failure == nil {
							wantRead = io.ErrClosedPipe
						}
					}
					first, second, closed, gotRead, gotWrite := io.GoLeanPrivatePipeClose(reader, writer, failure, other, writeSide)
					if first != nil || second != nil || !closed || gotRead != wantRead || gotWrite != wantWrite {
						t.Fatalf("write side=%t initial=(%v, %v) supplied=%v: returns=(%v, %v), closed=%t slots=(%v, %v), want (%v, %v)",
							writeSide, reader, writer, failure, first, second, closed, gotRead, gotWrite, wantRead, wantWrite)
					}
				}
			}
		}
	}
}
