package quotedprintable

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

var goLeanWriteFailure = errors.New("scripted callback failure")

type goLeanWriteSink struct {
	calls  [][]byte
	failAt int
}

func (sink *goLeanWriteSink) Write(data []byte) (int, error) {
	index := len(sink.calls)
	sink.calls = append(sink.calls, bytes.Clone(data))
	if index == sink.failAt {
		return 0, goLeanWriteFailure
	}
	return len(data), nil
}

func TestGoLeanQuotedPrintableWrite(t *testing.T) {
	var rows strings.Builder
	render := func(data []byte) {
		fmt.Fprint(&rows, len(data))
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
	}
	observe := func(failAt int, binary bool, split int, data []byte) {
		flag := 0
		if binary {
			flag = 1
		}
		fmt.Fprintf(&rows, "%d %d %d", failAt, flag, split)
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
		rows.WriteByte('|')
		sink := &goLeanWriteSink{failAt: failAt}
		report := func(writer *Writer, n int, err error) {
			if err != nil && err != goLeanWriteFailure {
				t.Fatalf("unexpected error %v", err)
			}
			fmt.Fprintf(&rows, "%d %t %t ", n, err != nil, writer.cr)
			render(writer.line[:writer.i])
			for _, call := range sink.calls {
				rows.WriteString(" / ")
				render(call)
			}
		}
		plain := NewWriter(sink)
		plain.Binary = binary
		report(plain, 0, plain.write(data))
		rows.WriteString(" | ")
		sink.calls = nil
		writer := NewWriter(sink)
		writer.Binary = binary
		n, err := writer.Write(data[:split])
		report(writer, n, err)
		rows.WriteString(" | ")
		if err != nil {
			rows.WriteString("skip")
		} else {
			n, err = writer.Write(data[split:])
			report(writer, n, err)
		}
		rows.WriteByte('\n')
	}
	for i, data := range [][]byte{nil, []byte("\r\n"), []byte(" \r\n=\x00"), []byte("\r=\n"),
		bytes.Repeat([]byte{'a'}, 75), append(bytes.Repeat([]byte{'a'}, 74), ' ', '\n'),
		append(bytes.Repeat([]byte{'a'}, 73), 255), bytes.Repeat([]byte{'='}, 80),
		bytes.Repeat([]byte{'\r', '\n'}, 80), bytes.Repeat([]byte{' '}, 77),
		[]byte("\r\r\n"), []byte("abc\x00def\r\n")} {
		for _, binary := range []bool{false, true} {
			for _, failAt := range []int{-1, 0, 1} {
				observe(failAt, binary, min(i, len(data)), data)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			data := make([]byte, j%25)
			for i := range data {
				data[i] = []byte{'a', '\n', '\r', ' ', '\t', '=', byte(random.Uint32())}[random.IntN(7)]
			}
			observe(j%4-1, j%2 == 0, random.IntN(len(data)+1), data)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_QUOTEDPRINTABLE_WRITE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
