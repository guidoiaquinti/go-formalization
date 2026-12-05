package io_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var failures = []error{nil, io.ErrClosedPipe, io.EOF, errors.New("fixture close")}

type writeOutcome struct {
	count int
	err   error
}

func TestGoLeanPipeTransfers(t *testing.T) {
	runGoLeanPipeTransfers(t, false)
	runGoLeanPipeTransfers(t, true)
}

func runGoLeanPipeTransfers(t *testing.T, private bool) {
	t.Helper()
	read := (*io.PipeReader).Read
	write := (*io.PipeWriter).Write
	if private {
		read, write = io.GoLeanPrivatePipeRead, io.GoLeanPrivatePipeWrite
	}
	var input strings.Builder
	var rows []string
	appendRow := func(wantN, wantTag int, fields ...any) {
		fmt.Fprintln(&input, fields...)
		rows = append(rows, fmt.Sprintf("%d %d", wantN, wantTag))
	}
	readCount, writeCount := 0, 0
	transfer := func(size, first, closeTag int) {
		reader, writer := io.Pipe()
		defer reader.Close()
		defer writer.Close()
		timer := time.AfterFunc(5*time.Second, func() {
			reader.Close()
			writer.Close()
		})
		defer timer.Stop()
		payload := make([]byte, size)
		for i := range payload {
			payload[i] = byte(i + 1)
		}
		done := make(chan writeOutcome, 1)
		go func() {
			count, err := write(writer, payload)
			done <- writeOutcome{count, err}
		}()
		requests := []int{first}
		if closeTag == 0 && first < size {
			requests = append(requests, size-first)
		}
		consumed := 0
		for _, capacity := range requests {
			result := bytes.Repeat([]byte{0xa5}, capacity+2)
			offered := size - consumed
			want := min(capacity, offered)
			n, err := read(reader, result[1:1+capacity])
			expected := bytes.Repeat([]byte{0xa5}, capacity+2)
			copy(expected[1:], payload[consumed:consumed+want])
			if n != want || err != nil || !bytes.Equal(result, expected) {
				t.Fatalf("size=%d first=%d close=%d: Read=(%d, %v, %x), want (%d nil %x)", size, first, closeTag, n, err, result, want, expected)
			}
			appendRow(want, 0, 0, capacity, offered)
			readCount++
			consumed += want
		}
		if closeTag != 0 {
			if err := reader.CloseWithError(failures[closeTag]); err != nil {
				t.Fatal(err)
			}
		}
		var written writeOutcome
		select {
		case written = <-done:
		case <-time.After(6 * time.Second):
			t.Fatal("pipe write did not finish")
		}
		if written.count != consumed || written.err != failures[closeTag] {
			t.Fatalf("size=%d first=%d close=%d: Write=(%d, %v), want (%d, %v)", size, first, closeTag, written.count, written.err, consumed, failures[closeTag])
		}
		fields := []any{2, size, closeTag}
		for _, capacity := range requests {
			fields = append(fields, capacity)
		}
		appendRow(consumed, closeTag, fields...)
		writeCount++
	}
	for size := range 6 {
		for first := range 6 {
			transfer(size, first, 0)
			if first < size {
				transfer(size, first, 1)
				transfer(size, first, 3)
			}
		}
	}
	for _, readerTag := range []int{0, 1, 3} {
		for _, writerTag := range []int{0, 2, 3} {
			if readerTag == 0 && writerTag == 0 {
				continue
			}
			reader, writer := io.Pipe()
			if readerTag != 0 {
				reader.CloseWithError(failures[readerTag])
			}
			if writerTag != 0 {
				writer.CloseWithError(failures[writerTag])
			}
			wantRead, wantWrite := 1, 1
			if readerTag == 0 {
				wantRead = writerTag
			}
			if writerTag == 0 {
				wantWrite = readerTag
			}
			if n, err := read(reader, make([]byte, 2)); n != 0 || err != failures[wantRead] {
				t.Fatalf("closed read=(%d, %v), want (0, %v)", n, err, failures[wantRead])
			}
			if n, err := write(writer, []byte{1}); n != 0 || err != failures[wantWrite] {
				t.Fatalf("closed write=(%d, %v), want (0, %v)", n, err, failures[wantWrite])
			}
			appendRow(0, wantRead, 1, readerTag, writerTag)
			appendRow(0, wantWrite, 2, 1, wantWrite)
			readCount++
			writeCount++
			reader.Close()
			writer.Close()
		}
	}
	if readCount != 89 || writeCount != 74 {
		t.Fatalf("private=%t: got %d read and %d write profiles", private, readCount, writeCount)
	}
	if private {
		dir := os.Getenv("GOLEAN_PIPE_TRANSFER_OUTPUT")
		if err := os.WriteFile(filepath.Join(dir, "input"), []byte(input.String()), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "expected"), []byte(strings.Join(rows, "\n")), 0600); err != nil {
			t.Fatal(err)
		}
	}
}
