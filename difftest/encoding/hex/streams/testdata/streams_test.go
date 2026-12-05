package hex

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var streamFault = errors.New("scripted I/O fault")

func replyError(code int) error {
	return []error{nil, io.EOF, io.ErrUnexpectedEOF, streamFault}[code]
}

func errorCode(err error) int {
	switch err {
	case nil:
		return 0
	case io.EOF:
		return 1
	case io.ErrUnexpectedEOF:
		return 2
	case streamFault:
		return 3
	default:
		if b, ok := err.(InvalidByteError); ok {
			return 4 + int(b)
		}
		panic("unrecognized stream error")
	}
}

func csv(raw []byte) string {
	formatted := make([]string, len(raw))
	for i, b := range raw {
		formatted[i] = strconv.Itoa(int(b))
	}
	return strings.Join(formatted, ",")
}

func putInput(rows *strings.Builder, raw ...[]byte) {
	for _, part := range raw {
		for _, b := range part {
			fmt.Fprintf(rows, " %d", b)
		}
	}
}

type writerPlan struct {
	mode, errorAt, code int
}

type streamWriter struct {
	writerPlan
	calls []string
}

func (w *streamWriter) Write(p []byte) (int, error) {
	w.calls = append(w.calls, csv(p))
	written := len(p)
	switch w.mode {
	case 1:
		written--
	case 2:
		written /= 2
	}
	var err error
	if len(w.calls) == w.errorAt {
		err = replyError(w.code)
	}
	return written, err
}

type streamReader struct {
	reply []byte
	err   error
	calls []int
}

func (r *streamReader) Read(p []byte) (int, error) {
	r.calls = append(r.calls, len(p))
	return copy(p, r.reply), r.err
}

func TestGoLeanHexStreams(t *testing.T) {
	var rows strings.Builder
	writer := new(streamWriter)
	for id, w := range []io.Writer{nil, (*streamWriter)(nil), writer} {
		e, ok := NewEncoder(w).(*encoder)
		if !ok || e == nil || e.w != w || e.err != nil || e.out != ([1024]byte{}) || len(writer.calls) != 0 {
			t.Fatalf("NewEncoder delegate %d did not preserve its identity and initial zero state", id)
		}
		e.out[0] = 165
		other := NewEncoder(w).(*encoder)
		fresh := e != other
		preserved := e.out[0] == 165
		silent := len(writer.calls) == 0
		if !fresh || !preserved || !silent || other.w != w || other.err != nil || other.out != ([1024]byte{}) {
			t.Fatal("NewEncoder did not allocate a fresh zeroed encoder without calling the writer")
		}
		fmt.Fprintf(&rows, "0 %d|%d|0|1024|true|%t|%t|%t\n", id, id, fresh, preserved, silent)
	}
	reader := new(streamReader)
	for id, r := range []io.Reader{nil, (*streamReader)(nil), reader} {
		d, ok := NewDecoder(r).(*decoder)
		if !ok || d == nil || d.r != r || d.err != nil || d.in != nil || d.arr != ([1024]byte{}) || len(reader.calls) != 0 {
			t.Fatalf("NewDecoder delegate %d did not preserve its identity and initial zero state", id)
		}
		other := NewDecoder(r).(*decoder)
		if d == other {
			t.Fatal("NewDecoder reused the same decoder pointer")
		}
		fmt.Fprintf(&rows, "1 %d|%d|0|true|1024|true|%t|%d\n", id, id, d != other, len(reader.calls))
	}

	write := func(raw []byte, sticky int, plan writerPlan) {
		t.Helper()
		w := &streamWriter{writerPlan: plan}
		e := &encoder{w: w, err: replyError(sticky)}
		count, err := e.Write(raw)
		wantCount, wantError := 0, sticky
		var calls []string
		formatted := []byte(fmt.Sprintf("%x", raw))
		for start := 0; start < len(formatted) && wantError == 0; start += 1024 {
			part := formatted[start:min(start+1024, len(formatted))]
			calls = append(calls, csv(part))
			switch plan.mode {
			case 0:
				wantCount += len(part) / 2
			case 1:
				wantCount += len(part)/2 - 1
			case 2:
				wantCount += len(part) / 4
			}
			if len(calls) == plan.errorAt {
				wantError = plan.code
			}
		}
		if count != wantCount || errorCode(err) != wantError || e.err != err || !slices.Equal(w.calls, calls) {
			t.Fatalf("Write(len=%d, sticky=%d, plan=%+v) returned (%d,%v) and %d calls, want (%d,%d) and %d calls", len(raw), sticky, plan, count, err, len(w.calls), wantCount, wantError, len(calls))
		}
		fmt.Fprintf(&rows, "2 %d %d %d %d", sticky, plan.mode, plan.errorAt, plan.code)
		putInput(&rows, raw)
		fmt.Fprintf(&rows, "|%d|%d|%s\n", wantCount, wantError, strings.Join(calls, ";"))
	}

	read := func(pending, payload []byte, length, sticky, code int) {
		t.Helper()
		r := &streamReader{reply: payload, err: replyError(code)}
		d := &decoder{r: r, err: replyError(sticky)}
		if len(pending) > 0 {
			copy(d.arr[:], pending)
			d.in = d.arr[:len(pending)]
		}
		dst := bytes.Repeat([]byte{125}, length)
		count, err := d.Read(dst)

		wantDst := bytes.Repeat([]byte{125}, length)
		buffer := slices.Clone(pending)
		wantError, readSize, wantCount := sticky, 0, 0
		if len(buffer) <= 1 && sticky == 0 {
			readSize = 1024 - len(buffer)
			buffer = append(buffer, payload...)
			wantError = code
			if code == 1 && len(buffer)%2 == 1 {
				last := buffer[len(buffer)-1]
				if digit(last) < 0 {
					wantError = 4 + int(last)
				} else {
					wantError = 2
				}
			}
		}
		for wantCount < length && len(buffer) >= 2 {
			high, low := digit(buffer[0]), digit(buffer[1])
			switch {
			case high < 0:
				wantError = 4 + int(buffer[0])
				buffer = nil
			case low < 0:
				wantError = 4 + int(buffer[1])
				buffer = nil
			default:
				wantDst[wantCount] = byte(high*16 + low)
				wantCount++
				buffer = buffer[2:]
			}
		}
		resultError := wantError
		if len(buffer) >= 2 {
			resultError = 0
		}
		var wantCalls []int
		if readSize != 0 {
			wantCalls = []int{readSize}
		}
		if count != wantCount || errorCode(err) != resultError || errorCode(d.err) != wantError ||
			!bytes.Equal(dst, wantDst) || !bytes.Equal(d.in, buffer) || !slices.Equal(r.calls, wantCalls) {
			t.Fatalf("Read(pending=%x, reply=%x, len=%d, sticky=%d, code=%d) yielded (%d,%v) dst=%x pending=%x sticky=%v calls=%v; want (%d,%d) dst=%x pending=%x sticky=%d calls=%v", pending, payload, length, sticky, code, count, err, dst, d.in, d.err, r.calls, wantCount, resultError, wantDst, buffer, wantError, wantCalls)
		}
		fmt.Fprintf(&rows, "3 %d %d %d %d", sticky, code, length, len(pending))
		putInput(&rows, pending, payload)
		fmt.Fprintf(&rows, "|%d|%d|%s|%s|%d|%d\n", wantCount, resultError, csv(wantDst), csv(buffer), wantError, readSize)
	}

	for _, length := range []int{0, 1, 511, 512, 513, 1024, 1025} {
		write(bytes.Repeat([]byte{0xaf}, length), 0, writerPlan{})
	}
	write([]byte{0xf0}, 3, writerPlan{})
	write(nil, 3, writerPlan{})
	write(bytes.Repeat([]byte{0x19}, 513), 0, writerPlan{mode: 1})
	write(bytes.Repeat([]byte{0x12}, 1025), 0, writerPlan{errorAt: 2, code: 3})
	write([]byte{1, 2, 3}, 0, writerPlan{mode: 2, errorAt: 1, code: 1})
	write([]byte{1, 2, 3}, 0, writerPlan{mode: 1, errorAt: 1, code: 2})
	read(nil, nil, 1, 0, 0)
	read(nil, nil, 1, 0, 1)
	read(nil, []byte("f"), 1, 0, 1)
	read(nil, []byte("!"), 1, 0, 1)
	read([]byte("A"), []byte("f"), 1, 0, 1)
	read(nil, []byte("41a"), 1, 0, 1)
	read(nil, []byte("41!"), 1, 0, 1)
	read(nil, []byte("41!!42"), 3, 0, 3)
	read([]byte("4142"), nil, 1, 3, 0)
	read([]byte("4142"), nil, 2, 3, 0)
	read([]byte("a"), bytes.Repeat([]byte("A"), 1023), 512, 0, 0)
	read(nil, bytes.Repeat([]byte("00"), 512), 1, 0, 1)
	read(nil, []byte("41"), 0, 0, 1)

	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		bytesFor := func(n int, hexBias bool) []byte {
			raw := make([]byte, n)
			for i := range raw {
				if hexBias && random.IntN(8) != 0 {
					raw[i] = "0123456789ABCDEFabcdef"[random.IntN(22)]
				} else {
					raw[i] = byte(random.Uint32())
				}
			}
			return raw
		}
		for i := range 17_000 {
			n := random.IntN(25)
			if i%4096 == 0 {
				n += 496
			}
			write(bytesFor(n, false), random.IntN(5)/3, writerPlan{random.IntN(3), random.IntN(4), random.IntN(4)})
			read(bytesFor(random.IntN(8), true), bytesFor(random.IntN(11), true), random.IntN(10),
				random.IntN(10)/4, random.IntN(4))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_HEX_STREAMS_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

func digit(b byte) int {
	if b >= 'A' && b <= 'F' {
		b += 'a' - 'A'
	}
	return strings.IndexByte("0123456789abcdef", b)
}
