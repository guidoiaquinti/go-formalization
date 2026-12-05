package xml

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type byteState struct {
	offset, start int64
	line, next    int
	reader, saved []byte
	err           error
	reads         int
}

var bytePriorErrors = []error{errors.New("byte state prior error A"), errors.New("byte state prior error B")}

type byteTestReader struct {
	remaining []byte
	calls     int
}

func (r *byteTestReader) ReadByte() (byte, error) {
	r.calls++
	if len(r.remaining) == 0 {
		return 0, io.EOF
	}
	b := r.remaining[0]
	r.remaining = r.remaining[1:]
	return b, nil
}

func byteTestBytes(data []byte) string {
	if data == nil {
		return "nil"
	}
	fields := []string{"some"}
	for _, b := range data {
		fields = append(fields, strconv.Itoa(int(b)))
	}
	return strings.Join(fields, ",")
}

func byteTestError(err error) string {
	switch err {
	case nil:
		return "clear"
	case io.EOF:
		return "eof"
	case bytePriorErrors[0]:
		return "0"
	case bytePriorErrors[1]:
		return "1"
	default:
		return fmt.Sprintf("unexpected(%T)", err)
	}
}

func byteTestState(s byteState) string {
	return fmt.Sprintf("%d %d %d %d %s %d %s %s", s.offset, s.start, s.line, s.next,
		byteTestBytes(s.reader), s.reads, byteTestBytes(s.saved), byteTestError(s.err))
}

func (s byteState) decoder() *Decoder {
	d := &Decoder{offset: s.offset, linestart: s.start, line: s.line, nextByte: s.next, err: s.err}
	if s.reader != nil {
		d.r = &byteTestReader{remaining: s.reader}
	}
	if s.saved != nil {
		d.saved = bytes.NewBuffer(bytes.Clone(s.saved))
	}
	return d
}

func byteTestObserve(d *Decoder) string {
	s := byteState{offset: d.offset, start: d.linestart, line: d.line, next: d.nextByte, err: d.err}
	if d.r != nil {
		r := d.r.(*byteTestReader)
		s.reader, s.reads = r.remaining, r.calls
	}
	if d.saved != nil {
		s.saved = d.saved.Bytes()
	}
	return byteTestState(s)
}

func byteTestTry(t *testing.T, run func() string) (out string) {
	t.Helper()
	defer func() {
		if panicValue := recover(); panicValue != nil {
			if _, ok := panicValue.(runtime.Error); !ok {
				t.Fatalf("unexpected panic %T: %v", panicValue, panicValue)
			}
			out = "panic"
		}
	}()
	return run()
}

func byteTestOutput(b byte, ok bool, after string) string {
	status := 0
	if ok {
		status = 1
	}
	return fmt.Sprintf("%d %d %s", b, status, after)
}

func byteTestGetSpec(s byteState) string {
	if s.err != nil {
		return byteTestOutput(0, false, byteTestState(s))
	}
	if s.next < 0 && s.reader == nil {
		return "panic"
	}
	if s.next < 0 && len(s.reader) == 0 {
		s.reads++
		s.err = io.EOF
		return byteTestOutput(0, false, byteTestState(s))
	}
	var b byte
	if s.next < 0 {
		b, s.reader = s.reader[0], s.reader[1:]
		s.reads++
		if s.saved != nil {
			s.saved = append(bytes.Clone(s.saved), b)
		}
	} else {
		b, s.next = byte(s.next%256), -1
	}
	s.offset++
	if b == 10 {
		s.start, s.line = s.offset, s.line+1
	}
	return byteTestOutput(b, true, byteTestState(s))
}

func byteTestUngetSpec(s byteState, b byte) string {
	s.offset, s.next = s.offset-1, int(b)
	if b == 10 {
		s.line--
	}
	return byteTestState(s)
}

func TestGoLeanDecoderByte(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_XML_BYTE_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	emit := func(present bool, s byteState, b byte) {
		t.Helper()
		var d, again *Decoder
		receiver := 0
		getWant, ungetWant := "panic", "panic"
		if present {
			receiver = 1
			d, again = s.decoder(), s.decoder()
			getWant, ungetWant = byteTestGetSpec(s), byteTestUngetSpec(s, b)
		}
		getGot := byteTestTry(t, func() string {
			b, ok := d.getc()
			return byteTestOutput(b, ok, byteTestObserve(d))
		})
		ungetGot := byteTestTry(t, func() string {
			again.ungetc(b)
			return byteTestObserve(again)
		})
		input := fmt.Sprintf("%d %d %d %d %d %d %s %s %s %d", strconv.IntSize, receiver,
			s.offset, s.start, s.line, s.next, byteTestBytes(s.reader), byteTestBytes(s.saved),
			byteTestError(s.err), b)
		if getGot != getWant || ungetGot != ungetWant {
			t.Fatalf("row %s: getc %q want %q, ungetc %q want %q", input, getGot, getWant, ungetGot, ungetWant)
		}
		if _, err := fmt.Fprintf(rows, "%s|%s|%s\n", input, getWant, ungetWant); err != nil {
			t.Fatal(err)
		}
	}
	emit(false, byteState{}, 0)
	emit(true, byteState{next: -1}, 10)
	emit(true, byteState{next: -1, reader: []byte{}, saved: []byte{}}, 10)
	emit(true, byteState{next: -1, reader: []byte{10, 0}, saved: []byte{}, offset: math.MaxInt64, line: math.MaxInt}, 10)
	emit(true, byteState{next: 10, reader: []byte{255}, saved: []byte{0}, offset: 75, start: 5}, 255)
	emit(true, byteState{next: 266, offset: 75, start: 5}, 0)
	emit(true, byteState{next: 255, reader: []byte{10}, saved: []byte{3}, offset: math.MinInt64, line: math.MinInt}, 10)
	emit(true, byteState{next: 0, err: io.EOF, saved: []byte{255}}, 10)
	emit(true, byteState{next: -1, err: bytePriorErrors[0], reader: []byte{10}}, 255)
	emit(true, byteState{next: -1, reader: []byte{0}, saved: []byte{255}, line: 42, start: 30}, 1)
	seeds := []int64{17, 2718, 65537}
	for sample, seed := range seeds {
		rng := rand.New(rand.NewSource(seed))
		randomBytes := func() []byte {
			if rng.Intn(4) == 0 {
				return nil
			}
			data := make([]byte, rng.Intn(9))
			rng.Read(data)
			if len(data) > 0 && rng.Intn(3) == 0 {
				data[0] = 10
			}
			return data
		}
		for range 50000*(sample+1)/len(seeds) - 50000*sample/len(seeds) {
			s := byteState{
				offset: int64(rng.Uint64()), start: int64(rng.Uint64()), line: int(rng.Uint64()),
				next: -1, reader: randomBytes(), saved: randomBytes(),
			}
			switch rng.Intn(4) {
			case 1:
				s.next = 10
			case 2:
				s.next = rng.Intn(512)
			case 3:
				s.next = -1 - rng.Intn(512)
			}
			switch rng.Intn(6) {
			case 1:
				s.err = io.EOF
			case 2:
				s.err = bytePriorErrors[rng.Intn(len(bytePriorErrors))]
			}
			b := byte(rng.Intn(256))
			if rng.Intn(3) == 0 {
				b = 10
			}
			emit(true, s, b)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
