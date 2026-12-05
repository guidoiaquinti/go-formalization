package lzw

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

var errTestByte = errors.New("test byte failure")
var errTestOld = errors.New("old")

type stateSink struct {
	attempts  [3]byte
	n, failAt int
}

func (s *stateSink) Write(p []byte) (int, error) { return len(p), nil }
func (s *stateSink) Flush() error                { return nil }
func (s *stateSink) WriteByte(b byte) error {
	index := s.n
	s.attempts[index] = b
	s.n++
	if s.failAt == index {
		return errTestByte
	}
	return nil
}

type statePlain struct{ io.Writer }

func TestGoLeanLZWWriterState(t *testing.T) {
	var rows strings.Builder
	var counts [5]int
	for op := range 3 {
		for sink := range 3 {
			for order := -1; order <= 2; order++ {
				for width := -1; width <= 10; width++ {
					for dirty := 0; dirty <= 1; dirty++ {
						if op == 0 && dirty == 1 || op == 2 && dirty == 0 {
							continue
						}
						got := stateInit(t, op, sink, order, width, dirty == 1)
						fmt.Fprintf(&rows, "%d %d %d %d %d 0|%s\n", op, sink, order, width, dirty, got)
						counts[op]++
					}
				}
			}
		}
	}
	var w Writer
	var sink stateSink
	for op := 3; op <= 4; op++ {
		appendCase := func(width, pending, value, code, failAt int) {
			bits := uint32(value)
			if op == 4 {
				bits <<= 32 - pending
			}
			got := statePack(t, op, &w, &sink, bits, pending, width, uint32(code), failAt)
			fmt.Fprintf(&rows, "%d %d %d %d %d %d|%s\n", op, bits, pending, width, code, failAt, got)
			counts[op]++
		}
		for width := 3; width <= 12; width++ {
			for pending := range 8 {
				for _, value := range []int{0, (1 << pending) - 1} {
					for _, code := range []int{0, 1, (1 << width) - 1} {
						for failAt := range 3 {
							appendCase(width, pending, value, code, failAt)
						}
					}
				}
			}
		}
		for _, seed := range []uint64{17, 103, 2027} {
			r := rand.New(rand.NewPCG(seed, 0))
			for range 17_000 {
				width, pending := 3+r.IntN(10), r.IntN(8)
				appendCase(width, pending, r.IntN(1<<pending), r.IntN(1<<width), r.IntN(3))
			}
		}
	}
	t.Logf("NewWriter=%d init=%d Reset=%d LSB=%d MSB=%d", counts[0], counts[1], counts[2], counts[3], counts[4])
	if err := os.WriteFile(os.Getenv("GOLEAN_LZW_WRITER_STATE"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

func stateInit(t *testing.T, op, sink, order, width int, dirty bool) string {
	direct := &stateSink{}
	var dst io.Writer
	switch sink {
	case 1:
		dst = direct
	case 2:
		dst = statePlain{direct}
	}
	var w Writer
	if dirty {
		w = Writer{w: &stateSink{}, order: MSB, write: (*Writer).writeMSB, litWidth: 7, width: 9,
			bits: 123, nBits: 6, hi: 28, overflow: 512, savedCode: 18, err: errTestOld}
		w.table[8123] = 41
	}
	switch op {
	case 0:
		w = *NewWriter(dst, Order(order), width).(*Writer)
	case 1:
		w.init(dst, Order(order), width)
	case 2:
		w.Reset(dst, Order(order), width)
	}
	sinkID := 0
	switch value := w.w.(type) {
	case nil:
	case *stateSink:
		sinkID = 3
		if value == direct {
			sinkID = 1
		}
	case *bufio.Writer:
		sinkID = 2
	default:
		t.Fatalf("unexpected underlying writer type %T", value)
	}
	if sinkID == 2 {
		// The wrapper accepts bytes, and forwards them only when flushed.
		if err := w.w.WriteByte(137); err != nil || direct.n != 0 {
			t.Fatalf("buffered destination did not buffer a byte: %v", err)
		}
	}
	impl := 0
	if w.write != nil {
		switch reflect.ValueOf(w.write).Pointer() {
		case reflect.ValueOf((*Writer).writeLSB).Pointer():
			impl = 1
		case reflect.ValueOf((*Writer).writeMSB).Pointer():
			impl = 2
		default:
			t.Fatal("unknown writer implementation")
		}
	}
	for i, value := range w.table {
		if i != 8123 && value != 0 {
			t.Fatalf("unexpected nonzero dictionary entry %d", i)
		}
	}
	errText := "ok"
	if w.err != nil {
		errText = w.err.Error()
	}
	return fmt.Sprintf("%d %d %d %d %d %d %d %d %d %d %d %s", sinkID, w.order, impl, w.litWidth,
		w.width, w.bits, w.nBits, w.hi, w.overflow, w.savedCode, w.table[8123], errText)
}

func statePack(t *testing.T, order int, w *Writer, sink *stateSink, bits uint32, pending, width int, code uint32, failAt int) string {
	*sink = stateSink{failAt: failAt}
	w.w, w.bits, w.nBits, w.width = sink, bits, uint(pending), uint(width)
	pack := (*Writer).writeLSB
	if order == 4 {
		pack = (*Writer).writeMSB
	}
	outcome := "ok"
	if err := pack(w, code); err != nil {
		if err != errTestByte {
			t.Fatalf("byte writer error identity was lost: %v", err)
		}
		outcome = "error"
	}
	// Enumerate the concatenated stream one bit at a time independently of
	// the production accumulator and its shifts.
	total := pending + width
	var stream [19]uint32
	for i := range total {
		part, length, index := code, width, i-pending
		if i < pending {
			part, length, index = bits, pending, i
			if order == 4 {
				part >>= 32 - pending
			}
		}
		if order == 4 {
			index = length - 1 - index
		}
		stream[i] = (part >> index) & 1
	}
	complete := total / 8
	wantAttempts := min(complete, failAt+1)
	wantAccepted := min(complete, failAt)
	wantError := failAt < complete
	if sink.n != wantAttempts || (outcome == "error") != wantError {
		t.Fatalf("width=%d pending=%d failure=%d: got %d attempts, outcome %s", width, pending, failAt, sink.n, outcome)
	}
	for i := range wantAttempts {
		var want uint32
		for j := range 8 {
			shift := j
			if order == 4 {
				shift = 7 - j
			}
			want |= stream[i*8+j] << shift
		}
		if sink.attempts[i] != byte(want) {
			t.Fatalf("byte %d: got %d want %d", i, sink.attempts[i], want)
		}
	}
	var wantBits uint32
	for i, bit := range stream[wantAccepted*8 : total] {
		shift := i
		if order == 4 {
			shift = 31 - i
		}
		wantBits |= bit << shift
	}
	if w.bits != wantBits || w.nBits != uint(total-wantAccepted*8) {
		t.Fatalf("residual after %d accepted bytes: got %d:%d want %d:%d", wantAccepted,
			w.bits, w.nBits, wantBits, total-wantAccepted*8)
	}
	var attempted [3]string
	for i, value := range sink.attempts[:sink.n] {
		attempted[i] = strconv.Itoa(int(value))
	}
	return fmt.Sprintf("%d %d [%s] %s", w.bits, w.nBits, strings.Join(attempted[:sink.n], ","), outcome)
}
