package main

import (
	"bytes"
	"crypto/cipher"
	"errors"
	"fmt"
	"io"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var (
	sentinel = errors.New("closer error")
	ignored  = errors.New("StreamWriter.Err is unused")
)

type typedError struct{}

func (*typedError) Error() string { return "typed nil error" }

type closer struct {
	calls  int
	result error
	panic  bool
}

func (*closer) Write([]byte) (int, error) { panic("unexpected write") }

var nilReceiverCalls int

func (c *closer) Close() error {
	if c == nil {
		nilReceiverCalls++
		return sentinel
	}
	c.calls++
	if c.panic {
		panic(sentinel)
	}
	return c.result
}

func invoke(writer io.Writer) (result error, raised any) {
	defer func() { raised = recover() }()
	return (cipher.StreamWriter{W: writer, Err: ignored}).Close(), nil
}

func main() {
	var typedNil *typedError
	var nilCloser *closer
	cases := []struct {
		writer io.Writer
		kind   int
		want   string
	}{
		{nil, 0, "nil|0"},
		{io.Discard, 0, "nil|0"},
		{&closer{}, 1, "nil|1"},
		{&closer{result: sentinel}, 2, "error 1|1"},
		{&closer{result: typedNil}, 3, "error 2|1"},
		{&closer{panic: true}, 4, "panic 1|1"},
		{nilCloser, 2, "error 1|1"},
	}
	var wire bytes.Buffer
	for i, row := range cases {
		result, raised := invoke(row.writer)
		var value string
		switch {
		case raised == sentinel && result == nil:
			value = "panic 1"
		case raised != nil:
			log.Fatalf("case %d: unexpected panic %v", i, raised)
		case result == nil:
			value = "nil"
		case result == sentinel:
			value = "error 1"
		case result == typedNil:
			value = "error 2"
		default:
			log.Fatalf("case %d: unexpected error %v", i, result)
		}
		calls := 0
		if writer, ok := row.writer.(*closer); ok {
			if writer == nil {
				calls = nilReceiverCalls
			} else {
				calls = writer.calls
			}
		}
		if got := fmt.Sprintf("%s|%d", value, calls); got != row.want {
			log.Fatalf("case %d: Go got %q, want %q", i, got, row.want)
		}
		fmt.Fprintln(&wire, row.kind)
	}
	for i, got := range check.LeanRows("godiff-cipher-stream-writer-close", len(cases), &wire) {
		if got != cases[i].want {
			log.Fatalf("case %d: Lean got %q, want %q", i, got, cases[i].want)
		}
	}
	fmt.Printf("%d Go and Lean StreamWriter.Close profiles matched\n", len(cases))
}
