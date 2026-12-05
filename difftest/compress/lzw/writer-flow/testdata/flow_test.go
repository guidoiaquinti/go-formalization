package lzw

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

var errTestFlowCode = errors.New("test code error")
var errTestFlowByte = errors.New("test byte error")
var errTestFlowFlush = errors.New("test flush error")
var errTestFlowOld = errors.New("test old error")

var flowCodes []string
var flowFailCode int

func writeTestFlowCode(w *Writer, code uint32) error {
	index := len(flowCodes)
	flowCodes = append(flowCodes, fmt.Sprintf("%d:%d", w.width, code))
	if index == flowFailCode {
		return errTestFlowCode
	}
	return nil
}

type flowDestination struct {
	finalByte                    int
	flushed, failByte, failFlush bool
}

func (d *flowDestination) Write(p []byte) (int, error) { return len(p), nil }
func (d *flowDestination) WriteByte(b byte) error {
	d.finalByte = int(b)
	if d.failByte {
		return errTestFlowByte
	}
	return nil
}
func (d *flowDestination) Flush() error {
	d.flushed = true
	if d.failFlush {
		return errTestFlowFlush
	}
	return nil
}

type flowPlain struct{ io.Writer }

func flowError(t *testing.T, err error) string {
	switch err {
	case nil:
		return "ok"
	case errClosed:
		return "closed"
	case errOutOfCodes:
		return "outOfCodes"
	case errTestFlowCode:
		return "code"
	case errTestFlowByte:
		return "byte"
	case errTestFlowFlush:
		return "flush"
	case errTestFlowOld:
		return "old"
	default:
		if err.Error() == "lzw: input byte too large for the litWidth" {
			return "literal"
		}
		t.Fatalf("unexpected writer error: %v", err)
		return ""
	}
}

func flowProfile(t *testing.T, rows *strings.Builder, w *Writer, op, lw, mode, msb, fail, pending, extra int, payload []byte) {
	t.Helper()
	dst := flowDestination{finalByte: 256, failByte: extra == 1, failFlush: extra == 2}
	*w = Writer{}
	w.init(&dst, Order(msb), lw)
	w.write = writeTestFlowCode
	if mode == 1 || mode == 2 || mode == 3 {
		w.savedCode = 1
	}
	if mode == 1 || mode == 3 {
		key := uint32(258)
		w.hi++
		w.table[(key>>12^key)&tableMask] = key<<12 | w.hi
	}
	switch mode {
	case 2:
		w.hi = w.overflow - 1
	case 3:
		w.hi, w.width, w.overflow = 4094, 12, 4096
	case 4:
		w.err = errTestFlowOld
	case 5:
		w.err = errClosed
	}
	w.nBits = uint(pending)
	if pending != 0 {
		w.bits = 5
		if msb == 1 {
			w.bits <<= 29
		}
	}
	flowCodes, flowFailCode = flowCodes[:0], fail
	var count int
	var err error
	switch op {
	case 0:
		count, err = w.Write(payload)
		if (err == nil && count != len(payload)) || (err != nil && count != 0) {
			t.Fatalf("Write(%v) returned inconsistent count=%d, error=%v", payload, count, err)
		}
		if mode < 4 && slices.ContainsFunc(payload, func(b byte) bool { return int(b) >= 1<<lw }) {
			if flowError(t, err) != "literal" || len(flowCodes) != 0 || w.err != err {
				t.Fatalf("invalid literal was not rejected before code output: payload=%v err=%v codes=%v", payload, err, flowCodes)
			}
		}
	case 1:
		err = w.Close()
		if mode < 4 {
			if w.err != errClosed {
				t.Fatal("Close did not set the closed error")
			}
			emissions := len(flowCodes)
			if second := w.Close(); second != nil || len(flowCodes) != emissions {
				t.Fatalf("second Close added code attempts or failed: %v", second)
			}
		}
	case 2:
		err = w.incHi()
		if mode == 3 && fail != 0 && (err != errOutOfCodes || w.width != uint(lw+1) || w.hi != uint32(1<<lw)+1) {
			t.Fatalf("code-space rollover did not reset the width and code index: %v", err)
		}
	}
	outcome := flowError(t, err)
	fmt.Fprintf(rows, "%d %d %d %d %d %d %d", op, lw, mode, msb, fail, pending, extra)
	for _, b := range payload {
		fmt.Fprintf(rows, " %d", b)
	}
	fmt.Fprint(rows, "|")
	if op == 0 {
		fmt.Fprintf(rows, "%d ", count)
	}
	var entries []uint32
	for _, entry := range w.table {
		if entry != 0 {
			entries = append(entries, entry)
		}
	}
	slices.Sort(entries)
	pairs := make([]string, len(entries))
	for i, entry := range entries {
		pairs[i] = fmt.Sprintf("%d:%d", entry>>12, entry&maxCode)
	}
	flush := 0
	if dst.flushed {
		flush = 1
	}
	fmt.Fprintf(rows, "%s %d %d %d %d %s %d [%s] [%s] %d %d\n", outcome, w.width, w.hi, w.overflow,
		w.savedCode, flowError(t, w.err), w.bits, strings.Join(flowCodes, ","), strings.Join(pairs, ","), dst.finalByte, flush)
}

func flowConstructor(t *testing.T, rows *strings.Builder, sinkID, order, width int) {
	direct := &flowDestination{}
	var dst io.Writer
	switch sinkID {
	case 1:
		dst = direct
	case 2:
		dst = flowPlain{direct}
	}
	w := newWriter(dst, Order(order), width)
	if w == nil {
		t.Fatal("newWriter returned nil")
	}
	sink := 0
	switch value := w.w.(type) {
	case nil:
	case *flowDestination:
		if value != direct {
			t.Fatal("newWriter changed direct sink identity")
		}
		sink = 1
	case *bufio.Writer:
		sink = 2
	default:
		t.Fatalf("newWriter selected sink %T", value)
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
	errText := "ok"
	if w.err != nil {
		errText = w.err.Error()
	}
	fmt.Fprintf(rows, "3 %d %d %d|%d %d %d %d %d %d %d %d %s\n", sinkID, order, width, sink, w.order,
		impl, w.litWidth, w.width, w.hi, w.overflow, w.savedCode, errText)
}

func TestGoLeanLZWWriterFlow(t *testing.T) {
	var rows strings.Builder
	var w Writer
	var counts [4]int
	for lw := 2; lw <= 8; lw++ {
		for msb := range 2 {
			for mode := range 6 {
				for fail := -1; fail <= 2; fail++ {
					for _, p := range [][]byte{nil, {0}, {1, 2}, {1, 2, 1, 2, 1, 2}, {255}, {0, 255}} {
						flowProfile(t, &rows, &w, 0, lw, mode, msb, fail, 0, 0, p)
						counts[0]++
					}
					for _, pending := range []int{0, 3} {
						for extra := range 3 {
							flowProfile(t, &rows, &w, 1, lw, mode, msb, fail, pending, extra, nil)
							counts[1]++
						}
					}
					flowProfile(t, &rows, &w, 2, lw, mode, msb, fail, 0, 0, nil)
					counts[2]++
				}
			}
		}
	}
	t.Logf("boundary profiles: Write=%d Close=%d incHi=%d", counts[0], counts[1], counts[2])
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			lw, mode := 2+rng.IntN(7), rng.IntN(6)
			var input [18]byte
			p := input[:rng.IntN(len(input)+1)]
			for i := range p {
				limit := 1 << lw
				if rng.IntN(3) == 0 {
					limit = 4
				}
				p[i] = byte(rng.IntN(limit))
			}
			if len(p) > 0 && rng.IntN(6) == 0 {
				p[rng.IntN(len(p))] = 255
			}
			flowProfile(t, &rows, &w, 0, lw, mode, rng.IntN(2), rng.IntN(6)-1, 0, 0, p)
			counts[0]++
		}
	}
	for sink := range 3 {
		for order := -1; order <= 2; order++ {
			for width := -1; width <= 10; width++ {
				flowConstructor(t, &rows, sink, order, width)
				counts[3]++
			}
		}
	}
	t.Logf("total profiles: Write=%d Close=%d incHi=%d newWriter=%d", counts[0], counts[1], counts[2], counts[3])
	if err := os.WriteFile(os.Getenv("GOLEAN_LZW_WRITER_FLOW"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
