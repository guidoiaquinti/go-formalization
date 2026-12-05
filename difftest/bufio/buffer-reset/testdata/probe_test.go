package bufio

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func observeReset(run func() string) (result string) {
	defer func() {
		if p := recover(); p != nil {
			if fmt.Sprint(p) != "runtime error: invalid memory address or nil pointer dereference" {
				panic(p)
			}
			result = "panic"
		}
	}()
	return run()
}

func fixtureBuffer(size int) []byte {
	if size < 0 {
		return nil
	}
	buf := make([]byte, size, size+1)
	buf[:cap(buf)][0] = 37
	return buf
}

func bufferLength(buf []byte) int {
	if buf == nil {
		return -1
	}
	return len(buf)
}

func verifyBufferIdentity(t *testing.T, want, got []byte) {
	t.Helper()
	if len(want) != len(got) || cap(want) != cap(got) || (want == nil) != (got == nil) {
		t.Fatal("buffer slice shape changed")
	}
	if want != nil && &want[:cap(want)][0] != &got[:cap(got)][0] {
		t.Fatal("buffer backing allocation changed")
	}
}

func TestGoLeanBufferReset(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_BUFIO_RESET_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	sticky := errors.New("sticky error")
	originalReader := strings.NewReader("old")
	newReader := strings.NewReader("new")
	originalWriter := new(bytes.Buffer)
	newWriter := new(bytes.Buffer)
	for i, row := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		fields, want, ok := strings.Cut(row, "\t")
		if !ok {
			t.Fatalf("row %d missing expectation", i)
		}
		var nilRecv, size, r, w, n, hasErr, lastByte, lastRune, target, privateSize int
		_, err := fmt.Sscan(fields, &nilRecv, &size, &r, &w, &n, &hasErr, &lastByte, &lastRune, &target, &privateSize)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		var priorError error
		if hasErr == 1 {
			priorError = sticky
		}
		initialReader := Reader{buf: fixtureBuffer(size), rd: originalReader, r: r, w: w,
			err: priorError, lastByte: lastByte, lastRuneSize: lastRune}
		initialWriter := Writer{buf: fixtureBuffer(size), wr: originalWriter, n: n, err: priorError}
		var reader, directReader *Reader
		var writer *Writer
		if nilRecv == 0 {
			copyReader, copyDirect, copyWriter := initialReader, initialReader, initialWriter
			reader, directReader, writer = &copyReader, &copyDirect, &copyWriter
		}
		renderReader := func(b *Reader) string {
			if b == nil {
				return "nil"
			}
			readers := [4]io.Reader{nil, newReader, originalReader, b}
			source := -1
			for i, input := range readers {
				if b.rd == input {
					source = i
				}
			}
			hasError := 0
			if b.err != nil {
				if b.err != sticky {
					t.Fatalf("row %d: unexpected reader error %v", i, b.err)
				}
				hasError = 1
			}
			return fmt.Sprintf("%d %d %d %d %d %d %d", bufferLength(b.buf), b.r, b.w, source,
				hasError, b.lastByte, b.lastRuneSize)
		}
		renderWriter := func(b *Writer) string {
			if b == nil {
				return "nil"
			}
			writers := [4]io.Writer{nil, newWriter, originalWriter, b}
			destination := -1
			for i, output := range writers {
				if b.wr == output {
					destination = i
				}
			}
			hasError := 0
			if b.err != nil {
				if b.err != sticky {
					t.Fatalf("row %d: unexpected writer error %v", i, b.err)
				}
				hasError = 1
			}
			return fmt.Sprintf("%d %d %d %d", bufferLength(b.buf), b.n, destination, hasError)
		}
		readerCount := observeReset(func() string { return fmt.Sprint(reader.Buffered()) })
		writerCount := observeReset(func() string { return fmt.Sprint(writer.Buffered()) })
		available := observeReset(func() string { return fmt.Sprint(writer.Available()) })
		rd := observeReset(func() string {
			inputs := [4]io.Reader{nil, newReader, originalReader, reader}
			reader.Reset(inputs[target])
			if reader != nil && (size >= 0 || target == 3) {
				verifyBufferIdentity(t, initialReader.buf, reader.buf)
			}
			return renderReader(reader)
		})
		direct := observeReset(func() string {
			inputs := [4]io.Reader{nil, newReader, originalReader, directReader}
			buffer := fixtureBuffer(privateSize)
			directReader.reset(buffer, inputs[target])
			verifyBufferIdentity(t, buffer, directReader.buf)
			return renderReader(directReader)
		})
		wr := observeReset(func() string {
			outputs := [4]io.Writer{nil, newWriter, originalWriter, writer}
			writer.Reset(outputs[target])
			if writer != nil && (size >= 0 || target == 3) {
				verifyBufferIdentity(t, initialWriter.buf, writer.buf)
			}
			return renderWriter(writer)
		})
		got := strings.Join([]string{rd, direct, wr, readerCount, writerCount, available}, " | ")
		if got != want {
			t.Fatalf("row %d (%s): Go %q, want %q", i, fields, got, want)
		}
	}
}
