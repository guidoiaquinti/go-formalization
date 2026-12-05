package hex

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

var dumpFailure = errors.New("test dump write failure")

type dumpWriter struct {
	fail       int
	short      bool
	calls      []string
	beforeCall func()
}

func (w *dumpWriter) Write(p []byte) (int, error) {
	if w.beforeCall != nil {
		w.beforeCall()
	}
	w.calls = append(w.calls, renderDumpBytes(p))
	if len(w.calls) == w.fail {
		return len(p) / 2, dumpFailure
	}
	if w.short {
		return len(p) / 2, nil
	}
	return len(p), nil
}

func renderDumpBytes(b []byte) string {
	s := make([]string, len(b))
	for i, v := range b {
		s[i] = strconv.Itoa(int(v))
	}
	return strings.Join(s, ",")
}

// Build complete lines independently of how the streaming writer batches them.
func referenceDump(data []byte) string {
	var out strings.Builder
	for i := 0; i < len(data); i += 16 {
		line := data[i:min(i+16, len(data))]
		fmt.Fprintf(&out, "%08x  ", i)
		var right []byte
		for j := range 16 {
			if j == 8 {
				out.WriteByte(' ')
			}
			if j >= len(line) {
				out.WriteString("   ")
				continue
			}
			fmt.Fprintf(&out, "%02x ", line[j])
			right = append(right, displayByte(line[j]))
		}
		fmt.Fprintf(&out, " |%s|\n", right)
	}
	return out.String()
}

func displayByte(b byte) byte {
	if b >= 32 && b <= 126 {
		return b
	}
	return '.'
}

type checkpoint struct {
	count int
	total uint
	used  int
	right string
}

type event struct {
	bytes string
	after checkpoint
}

func field(text string, col int) string {
	switch col {
	case 7:
		return text + "  "
	case 15:
		return text + "  |"
	default:
		return text + " "
	}
}

// Derive the successful event sequence, then select the state immediately
// before the failing event. The attempted event remains visible to the writer.
func writeEvents(initial checkpoint, data []byte) []event {
	var events []event
	state := initial
	for _, b := range data {
		if state.used == 0 {
			events = append(events, event{fmt.Sprintf("%08x  ", uint32(state.total)), state})
		}
		state.count++
		state.used++
		state.total++
		state.right += string(displayByte(b))
		events = append(events, event{field(fmt.Sprintf("%02x", b), state.used-1), state})
		if state.used == 16 {
			right := state.right
			state.used = 0
			state.right = ""
			events = append(events, event{right + "|\n", state})
		}
	}
	return events
}

func closeEvents(initial checkpoint) []event {
	if initial.used == 0 {
		return nil
	}
	var events []event
	state := initial
	for col := initial.used; col < 16; col++ {
		state.used = col + 1
		events = append(events, event{field("  ", col), state})
	}
	return append(events, event{initial.right + "|\n", state})
}

func referenceEvents(initial checkpoint, events []event, fail int) (checkpoint, int, []string) {
	state := initial
	var calls []string
	for i, e := range events {
		calls = append(calls, renderDumpBytes([]byte(e.bytes)))
		if i+1 == fail {
			return state, 1, calls
		}
		state = e.after
	}
	return state, 0, calls
}

func encodeDumpResult(state checkpoint, code int, closed bool, calls []string) string {
	return fmt.Sprintf("%d|%d|%d|%d|%t|%s|%s", state.count, code, state.total, state.used,
		closed, renderDumpBytes([]byte(state.right)), strings.Join(calls, ";"))
}

func TestGoLeanHexDump(t *testing.T) {
	var rows strings.Builder
	var nilWriter *dumpWriter
	for id, w := range []io.Writer{nil, nilWriter, &dumpWriter{}} {
		a, b := Dumper(w).(*dumper), Dumper(w).(*dumper)
		if a == b || a.w != w || a.used != 0 || a.n != 0 || a.closed || a.rightChars != [18]byte{} || a.buf != [14]byte{} {
			t.Fatalf("constructor writer class %d changed identity or initial state", id)
		}
		calls := 0
		if w, ok := w.(*dumpWriter); ok && w != nil {
			calls = len(w.calls)
			if calls != 0 {
				t.Fatalf("constructor delegated for writer class %d", id)
			}
		}
		fmt.Fprintf(&rows, "1 %d|%d|%d|%d|%t|%t|%s|%s|%d\n", id, id, a.n, a.used, a.closed,
			a != b, renderDumpBytes(a.rightChars[:]), renderDumpBytes(a.buf[:]), calls)
	}
	add := func(data, right []byte, total uint, closed bool, fail int, short bool) {
		t.Helper()
		expectedDump := referenceDump(data)
		if got := Dump(data); got != expectedDump {
			t.Fatalf("Dump(%x) = %q; want %q", data, got, expectedDump)
		}
		fmt.Fprint(&rows, "0")
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprintf(&rows, "|%s\n", renderDumpBytes([]byte(expectedDump)))
		for _, mode := range []int{2, 3} {
			writer := &dumpWriter{fail: fail, short: short}
			d := Dumper(writer).(*dumper)
			d.n, d.used, d.closed = total, len(right), closed
			copy(d.rightChars[:], right)
			state := checkpoint{total: total, used: len(right), right: string(right)}
			var code int
			var calls []string
			outClosed := closed
			if mode == 2 {
				if closed {
					code = 2
				} else {
					state, code, calls = referenceEvents(state, writeEvents(state, data), fail)
				}
			} else {
				if !closed {
					state, code, calls = referenceEvents(state, closeEvents(state), fail)
				}
				outClosed = true
				state.right = ""
			}
			var n int
			var err error
			if mode == 2 {
				n, err = d.Write(data)
			} else {
				writer.beforeCall = func() {
					if !d.closed {
						t.Fatal("Close delegated before marking the receiver closed")
					}
				}
				err = d.Close()
			}
			gotCode := 0
			if err == dumpFailure {
				gotCode = 1
			} else if err != nil && err.Error() == "encoding/hex: dumper closed" {
				gotCode = 2
			} else if err != nil {
				t.Fatalf("unexpected error %v", err)
			}
			gotState := checkpoint{count: n, total: d.n, used: d.used}
			if mode == 2 {
				gotState.right = string(d.rightChars[:d.used])
			}
			want := encodeDumpResult(state, code, outClosed, calls)
			if got := encodeDumpResult(gotState, gotCode, d.closed, writer.calls); got != want {
				t.Fatalf("mode=%d data=%x right=%x n=%d closed=%t fail=%d short=%t: got %q; want %q",
					mode, data, right, total, closed, fail, short, got, want)
			}
			closedToken := 0
			if closed {
				closedToken = 1
			}
			fmt.Fprintf(&rows, "%d %d %d %d %d", mode, closedToken, total, fail, len(right))
			for _, b := range right {
				fmt.Fprintf(&rows, " %d", b)
			}
			if mode == 2 {
				for _, b := range data {
					fmt.Fprintf(&rows, " %d", b)
				}
			}
			fmt.Fprintf(&rows, "|%s\n", want)
		}
	}
	for i, size := range []int{0, 1, 7, 8, 9, 15, 16, 17, 31, 32, 33, 48, 1, 1, 1, 1} {
		data := bytes.Repeat([]byte{byte(i + 30)}, size)
		right := bytes.Repeat([]byte{'x'}, i%16)
		add(data, right, uint(0xfffffff0)+uint(i), i == 1, i%5, i%2 == 0)
	}
	// Explicitly fail the full right column after committing the 16th byte.
	add([]byte{65}, bytes.Repeat([]byte{88}, 7), 7, false, 1, false)
	add([]byte{0xff}, bytes.Repeat([]byte{'x'}, 15), 15, false, 2, false)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			data := make([]byte, rng.IntN(42))
			right := make([]byte, rng.IntN(16))
			for i := range data {
				data[i] = byte(rng.Uint32())
			}
			for i := range right {
				right[i] = displayByte(byte(rng.Uint32()))
			}
			add(data, right, uint(rng.Uint32()), rng.IntN(13) == 0, rng.IntN(55), rng.IntN(2) == 0)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_HEX_DUMP_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
