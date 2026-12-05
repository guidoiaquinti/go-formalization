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

var goLeanBufferFailure = errors.New("scripted writer failure")

type goLeanBufferWriter struct {
	failed bool
	calls  [][]byte
}

func (w *goLeanBufferWriter) Write(data []byte) (int, error) {
	w.calls = append(w.calls, bytes.Clone(data))
	if w.failed {
		return 0, goLeanBufferFailure
	}
	return len(data), nil
}

func TestGoLeanQuotedPrintableWriterBuffer(t *testing.T) {
	var rows strings.Builder
	bit := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	render := func(data []byte) {
		fmt.Fprint(&rows, len(data))
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
	}
	observe := func(failed, cr, binary bool, b byte, initial []byte) {
		fmt.Fprintf(&rows, "%d %d %d %d", bit(failed), bit(cr), bit(binary), b)
		for _, b := range initial {
			fmt.Fprintf(&rows, " %d", b)
		}
		rows.WriteByte('|')
		callback := &goLeanBufferWriter{failed: failed}
		new := NewWriter(callback)
		if new.w != callback || new.i != 0 || new.cr || new.Binary || len(callback.calls) != 0 {
			t.Fatal("NewWriter initialized the wrong fields")
		}
		fmt.Fprintf(&rows, "false %t %t ", new.cr, new.Binary)
		render(new.line[:new.i])
		operations := []func(*Writer) error{
			(*Writer).flush, (*Writer).insertCRLF, (*Writer).insertSoftLineBreak,
			func(w *Writer) error { return w.encode(b) }, (*Writer).checkLastByte, (*Writer).Close,
		}
		for _, operation := range operations {
			w := NewWriter(callback)
			w.i = copy(w.line[:], initial)
			w.cr, w.Binary = cr, binary
			callback.calls = nil
			err := operation(w)
			if err != nil && err != goLeanBufferFailure {
				t.Fatalf("unexpected callback result %v", err)
			}
			fmt.Fprintf(&rows, " | %t %t %t ", err != nil, w.cr, w.Binary)
			render(w.line[:w.i])
			for _, call := range callback.calls {
				rows.WriteString(" / ")
				render(call)
			}
		}
		rows.WriteByte('\n')
	}
	for _, size := range []int{0, 1, 2, 68, 69, 70, 71, 72, 73, 74, 75} {
		for _, tail := range []byte{'x', ' ', '\t'} {
			for _, failed := range []bool{false, true} {
				line := bytes.Repeat([]byte{tail}, size)
				observe(failed, true, false, 0xff, line)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			size := j % 12
			if j%32 == 0 {
				size = 69 + j%7
			}
			line := bytes.Repeat([]byte{'a'}, size)
			if len(line) > 0 {
				line[len(line)-1] = []byte{'X', ' ', '\t'}[random.IntN(3)]
			}
			observe(j%2 == 0, j%3 == 0, j%5 == 0, byte(random.Uint32()), line)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_QUOTEDPRINTABLE_WRITER_BUFFER_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
