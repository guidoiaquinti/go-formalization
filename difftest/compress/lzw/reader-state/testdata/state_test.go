package lzw

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"reflect"
	"strings"
	"testing"
)

var errTestReadByte = errors.New("test byte failure")
var errTestReaderOld = errors.New("old")

type testReaderSource struct {
	data             []byte
	attempts, closes int
	exhausted        error
}

func (s *testReaderSource) Read(p []byte) (int, error) {
	if len(s.data) == 0 {
		return 0, s.exhausted
	}
	n := copy(p, s.data)
	s.data = s.data[n:]
	return n, nil
}

func (s *testReaderSource) ReadByte() (byte, error) {
	s.attempts++
	if len(s.data) == 0 {
		return 0, s.exhausted
	}
	value := s.data[0]
	s.data = s.data[1:]
	return value, nil
}

func (s *testReaderSource) Close() error {
	s.closes++
	return errors.New("source must stay open")
}

type testPlainReader struct{ io.Reader }

func TestGoLeanLZWReaderState(t *testing.T) {
	var rows strings.Builder
	var counts [6]int
	for op := range 3 {
		for source := range 3 {
			for order := -1; order <= 2; order++ {
				for width := -1; width <= 10; width++ {
					for dirty := 0; dirty <= 1; dirty++ {
						if op == 0 && dirty == 1 || op == 2 && dirty == 0 {
							continue
						}
						got := stateReaderInit(t, op, source, order, width, dirty == 1)
						fmt.Fprintf(&rows, "%d %d %d %d %d|%s\n", op, source, order, width, dirty, got)
						counts[op]++
					}
				}
			}
		}
	}
	for dirty := range 2 {
		fmt.Fprintf(&rows, "3 0 0 0 %d|%s\n", dirty, stateReaderInit(t, 3, 0, 0, 0, dirty == 1))
		counts[3]++
	}
	var reader Reader
	var source testReaderSource
	for op := 4; op <= 5; op++ {
		appendCase := func(width, pending, value int, data []byte) {
			bits := uint32(value)
			if op == 5 {
				bits <<= 32 - pending
			}
			got := stateReadCode(t, op, &reader, &source, bits, pending, width, data)
			fmt.Fprintf(&rows, "%d %d %d %d", op, bits, pending, width)
			for _, b := range data {
				fmt.Fprintf(&rows, " %d", b)
			}
			fmt.Fprintf(&rows, "|%s\n", got)
			counts[op]++
		}
		for width := 3; width <= 12; width++ {
			for pending := range 8 {
				for _, value := range []int{0, (1 << pending) - 1} {
					for _, data := range [][]byte{nil, {0}, {255}, {0, 255}, {255, 0}, {165, 129}} {
						appendCase(width, pending, value, data)
					}
				}
			}
		}
		for _, seed := range []uint64{17, 103, 2027} {
			r := rand.New(rand.NewPCG(seed, 0))
			for range 17_000 {
				width, pending := 3+r.IntN(10), r.IntN(8)
				data := [2]byte{byte(r.Uint32()), byte(r.Uint32())}
				appendCase(width, pending, r.IntN(1<<pending), data[:r.IntN(3)])
			}
		}
	}
	t.Logf("NewReader=%d init=%d Reset=%d Close=%d LSB=%d MSB=%d", counts[0], counts[1], counts[2], counts[3], counts[4], counts[5])
	if err := os.WriteFile(os.Getenv("GOLEAN_LZW_READER_STATE"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

func stateReaderInit(t *testing.T, op, kind, order, width int, dirty bool) string {
	direct := &testReaderSource{data: []byte{137}, exhausted: io.EOF}
	old := &testReaderSource{exhausted: io.EOF}
	var src io.Reader
	switch kind {
	case 1:
		src = direct
	case 2:
		src = testPlainReader{direct}
	}
	var r Reader
	if dirty {
		r = Reader{r: old, read: (*Reader).readMSB, litWidth: 7, width: 9, bits: 123, nBits: 6, clear: 8,
			eof: 9, hi: 28, overflow: 512, last: 18, err: errTestReaderOld, o: 3, toRead: []byte{4, 5}}
		r.prefix[246] = 41
		r.suffix[789] = 42
		r.output[456] = 43
	}
	switch op {
	case 0:
		r = *NewReader(src, Order(order), width).(*Reader)
	case 1:
		r.init(src, Order(order), width)
	case 2:
		r.Reset(src, Order(order), width)
	case 3:
		if err := r.Close(); err != nil || r.err != errClosed || old.closes != 0 {
			t.Fatalf("Close=%v, read error=%v, upstream close calls=%d", err, r.err, old.closes)
		}
		if err := r.Close(); err != nil || r.err != errClosed || old.closes != 0 {
			t.Fatalf("repeated Close=%v, read error=%v, upstream close calls=%d", err, r.err, old.closes)
		}
	}
	source := 0
	switch value := r.r.(type) {
	case nil:
	case *testReaderSource:
		source = 3
		if value == direct {
			source = 1
		}
	case *bufio.Reader:
		source = 2
		if b, err := value.ReadByte(); b != 137 || err != nil {
			t.Fatalf("wrapped source: got %d,%v", b, err)
		}
	default:
		t.Fatalf("unexpected underlying reader type %T", value)
	}
	impl := 0
	if r.read != nil {
		switch reflect.ValueOf(r.read).Pointer() {
		case reflect.ValueOf((*Reader).readLSB).Pointer():
			impl = 1
		case reflect.ValueOf((*Reader).readMSB).Pointer():
			impl = 2
		default:
			t.Fatal("unknown reader implementation")
		}
	}
	for i, value := range r.prefix {
		if i != 246 && value != 0 {
			t.Fatalf("unexpected nonzero prefix entry %d", i)
		}
	}
	for i, value := range r.suffix {
		if i != 789 && value != 0 {
			t.Fatalf("unexpected nonzero suffix entry %d", i)
		}
	}
	for i, value := range r.output {
		if i != 456 && value != 0 {
			t.Fatalf("unexpected nonzero output byte %d", i)
		}
	}
	errText := "ok"
	if r.err != nil {
		errText = r.err.Error()
	}
	return fmt.Sprintf("%d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %s",
		source, impl, r.litWidth, r.width, r.bits, r.nBits, r.clear, r.eof, r.hi, r.overflow, r.last,
		r.prefix[246], r.suffix[789], r.output[456], r.o, len(r.toRead), errText)
}

func stateReadCode(t *testing.T, op int, r *Reader, s *testReaderSource, bits uint32, pending, width int, data []byte) string {
	exhausted := error(errTestReadByte)
	if width%2 == 0 {
		exhausted = io.EOF
	}
	*s = testReaderSource{data: data, exhausted: exhausted}
	r.r, r.bits, r.nBits, r.width = s, bits, uint(pending), uint(width)
	read := (*Reader).readLSB
	if op == 5 {
		read = (*Reader).readMSB
	}
	code, err := read(r)
	need := (max(0, width-pending) + 7) / 8
	successfulReads := min(need, len(data))
	wantError := successfulReads != need
	outcome := "ok"
	if wantError {
		outcome = "error"
		if err != exhausted {
			t.Fatalf("read returned %v, want the original source error %v", err, exhausted)
		}
	} else if err != nil {
		t.Fatalf("unexpected byte source error: %v", err)
	}
	attempts := successfulReads
	if wantError {
		attempts++
	}
	var stream [23]uint32
	total := pending + 8*successfulReads
	for i := range total {
		part, length, index := bits, pending, i
		if i >= pending {
			offset := i - pending
			part, length, index = uint32(data[offset/8]), 8, offset%8
		} else if op == 5 {
			part >>= 32 - pending
		}
		if op == 5 {
			index = length - 1 - index
		}
		stream[i] = (part >> index) & 1
	}
	var wantCode uint16
	consumed := 0
	if !wantError {
		consumed = width
		for i, bit := range stream[:width] {
			shift := i
			if op == 5 {
				shift = width - 1 - i
			}
			wantCode |= uint16(bit) << shift
		}
	}
	var wantBits uint32
	for i, bit := range stream[consumed:total] {
		shift := i
		if op == 5 {
			shift = 31 - i
		}
		wantBits |= bit << shift
	}
	if code != wantCode || r.bits != wantBits || r.nBits != uint(total-consumed) || s.attempts != attempts {
		t.Fatalf("(%d,%d,%d,%v): got code=%d bits=%d count=%d attempts=%d; want %d %d %d %d",
			op, pending, width, data, code, r.bits, r.nBits, s.attempts, wantCode, wantBits, total-consumed, attempts)
	}
	return fmt.Sprintf("%d %d %d %d %s", code, r.bits, r.nBits, s.attempts, outcome)
}
