package io_test

import (
	"io"
	"testing"
)

type reviewReader struct {
	readCalls, closeCalls int
}

func (r *reviewReader) Read([]byte) (int, error) {
	r.readCalls++
	return 0, io.EOF
}

func (r *reviewReader) Close() error {
	r.closeCalls++
	return io.ErrClosedPipe
}

type reviewTransferReader struct {
	reviewReader
	writeCalls int
	writer     io.Writer
}

func (r *reviewTransferReader) WriteTo(w io.Writer) (int64, error) {
	r.writeCalls++
	r.writer = w
	return 37, io.ErrShortWrite
}

type reviewWriter struct{}

func (*reviewWriter) Write([]byte) (int, error) { panic("delegate did not request a write") }

func TestGoLeanReviewWrappers(t *testing.T) {
	t.Run("NopCloser", func(t *testing.T) {
		plain := &reviewReader{}
		fast := &reviewTransferReader{}
		var typedNil *reviewTransferReader
		for _, test := range []struct {
			reader io.Reader
			fast   bool
		}{{nil, false}, {plain, false}, {fast, true}, {typedNil, true}} {
			wrapper := io.NopCloser(test.reader)
			switch wrapper := wrapper.(type) {
			case io.GoLeanReviewNopCloser:
				if test.fast || wrapper.Reader != test.reader {
					t.Fatalf("plain wrapper retains %T, want %T", wrapper.Reader, test.reader)
				}
			case io.GoLeanReviewNopCloserWriterTo:
				if !test.fast || wrapper.Reader != test.reader {
					t.Fatalf("transfer wrapper retains %T, want %T", wrapper.Reader, test.reader)
				}
			default:
				t.Fatalf("unexpected wrapper %T", wrapper)
			}
			if _, fast := wrapper.(io.WriterTo); fast != test.fast {
				t.Fatalf("wrapper %T implements io.WriterTo = %t, want %t", wrapper, fast, test.fast)
			}
		}
		if *plain != (reviewReader{}) || *fast != (reviewTransferReader{}) {
			t.Fatal("construction invoked the retained reader")
		}
	})
	t.Run("nopCloserWriterTo.Close", func(t *testing.T) {
		reader := &reviewTransferReader{}
		var typedNil *reviewTransferReader
		for _, r := range []io.Reader{nil, typedNil, reader} {
			wrapper := io.GoLeanReviewNopCloserWriterTo{Reader: r}
			for range 3 {
				if err := wrapper.Close(); err != nil {
					t.Fatalf("Close with %T returned %v", r, err)
				}
			}
		}
		if *reader != (reviewTransferReader{}) {
			t.Fatal("Close invoked the retained reader")
		}
	})
	t.Run("nopCloserWriterTo.WriteTo", func(t *testing.T) {
		reader := &reviewTransferReader{}
		wrapper := io.GoLeanReviewNopCloserWriterTo{Reader: reader}
		var typedNil *reviewWriter
		for i, writer := range []io.Writer{&reviewWriter{}, nil, typedNil} {
			n, err := wrapper.WriteTo(writer)
			if n != 37 || err != io.ErrShortWrite || reader.writer != writer || reader.writeCalls != i+1 {
				t.Fatalf("WriteTo with %T returned (%d, %v) with writer %T and %d calls", writer, n, err, reader.writer, reader.writeCalls)
			}
		}
		if reader.reviewReader != (reviewReader{}) {
			t.Fatal("WriteTo invoked an unrelated reader method")
		}
	})
	t.Run("nopCloserWriterTo.WriteTo assertion", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("direct wrapper with a plain reader did not panic")
			}
		}()
		_, _ = (io.GoLeanReviewNopCloserWriterTo{Reader: &reviewReader{}}).WriteTo(nil)
	})
	t.Run("eofReader.Read", func(t *testing.T) {
		buffer := [...]byte{0x17, 0x29, 0x38, 0x4a}
		want := buffer
		for _, dst := range [][]byte{nil, buffer[1:1], buffer[1:3]} {
			for range 3 {
				n, err := (io.GoLeanReviewEofReader{}).Read(dst)
				if n != 0 || err != io.EOF || buffer != want {
					t.Fatalf("Read(len=%d) returned (%d, %v), backing array %x, want (0, io.EOF), %x", len(dst), n, err, buffer, want)
				}
			}
		}
	})
}
