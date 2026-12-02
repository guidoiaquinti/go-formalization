package main

import (
	"bytes"
	"crypto/cipher"
	"errors"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var (
	sentinel = errors.New("writer error")
	panics   = [2]*int{new(int), new(int)}
)

type typedError struct{}

func (*typedError) Error() string { return "typed nil error" }

type fixture struct {
	source []byte
	count  int
	mode   int
}

type stream struct {
	row   fixture
	calls int
}

func (s *stream) XORKeyStream(dst, src []byte) {
	s.calls++
	if len(dst) != len(src) || !bytes.Equal(src, s.row.source) {
		panic("wrong stream input")
	}
	for i, b := range src {
		if dst[i] != 0 || &dst[i] == &src[i] {
			panic("destination was not a fresh zeroed buffer")
		}
		dst[i] = b ^ 0xa5
	}
	if s.row.mode == 4 {
		panic(panics[1])
	}
}

type writer struct {
	stream  *stream
	calls   int
	written []byte
}

func (w *writer) Write(input []byte) (int, error) {
	w.calls++
	if w.stream.calls != 1 {
		panic("writer called before stream")
	}
	w.written = bytes.Clone(input)
	row := w.stream.row
	switch row.mode {
	case 1:
		return row.count, sentinel
	case 2:
		var err *typedError
		return row.count, err
	case 3:
		panic(panics[0])
	default:
		return row.count, nil
	}
}

func invoke(stream *stream, writer *writer, src []byte) (n int, err error, raised any) {
	defer func() { raised = recover() }()
	n, err = (cipher.StreamWriter{S: stream, W: writer, Err: errors.New("unused")}).Write(src)
	return
}

func checkRow(row fixture) string {
	s := &stream{row: row}
	w := &writer{stream: s}
	source := bytes.Clone(row.source)
	n, err, raised := invoke(s, w, source)
	if s.calls != 1 || !bytes.Equal(source, row.source) {
		log.Fatalf("stream calls or source changed: %+v", row)
	}
	if row.mode == 4 {
		if raised != panics[1] || w.calls != 0 {
			log.Fatalf("stream panic not forwarded: %+v", row)
		}
		return "panic:4|-"
	}
	transformed := make([]byte, len(source))
	octets := make([]string, len(source))
	for i, b := range source {
		transformed[i] = b ^ 0xa5
		octets[i] = strconv.Itoa(int(transformed[i]))
	}
	if w.calls != 1 || !bytes.Equal(w.written, transformed) {
		log.Fatalf("wrong writer calls or output: %+v", row)
	}
	output := "|" + strings.Join(octets, ",")
	if row.mode == 3 {
		if raised != panics[0] {
			log.Fatalf("writer panic not forwarded: %+v", row)
		}
		return "panic:3" + output
	}
	if raised != nil || n != row.count {
		log.Fatalf("unexpected result for %+v: %d %v %v", row, n, err, raised)
	}
	var expected error
	status := "nil"
	switch {
	case row.mode == 1:
		expected, status = sentinel, "error1"
	case row.mode == 2:
		var typedNil *typedError
		expected, status = typedNil, "error2"
	case row.count != len(source):
		expected, status = io.ErrShortWrite, "short"
	}
	if err != expected {
		log.Fatalf("wrong error for %+v: got %v, want %v", row, err, expected)
	}
	return fmt.Sprintf("%d:%s%s", row.count, status, output)
}

func main() {
	var wire bytes.Buffer
	var expected []string
	add := func(row fixture) {
		fmt.Fprintf(&wire, "%d %d %d", len(row.source), row.count, row.mode)
		for _, b := range row.source {
			fmt.Fprintf(&wire, " %d", b)
		}
		fmt.Fprintln(&wire)
		expected = append(expected, checkRow(row))
	}
	for size := range 4 {
		source := []byte{0, 0x7f, 0xff}[:size]
		for count := -1; count <= size+1; count++ {
			for mode := range 3 {
				add(fixture{source, count, mode})
			}
		}
		add(fixture{source: source, mode: 3})
		add(fixture{source: source, mode: 4})
	}
	for i, got := range check.LeanRows("godiff-cipher-stream-writer-write", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean stream writer cases matched\n", len(expected))
}
