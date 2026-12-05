package gzip

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

var goLeanFieldError = errors.New("scripted field error")

type goLeanFieldCall struct {
	stringWrite bool
	data        []byte
}

type goLeanFieldSink struct {
	failAt int
	calls  []goLeanFieldCall
}

func (sink *goLeanFieldSink) record(stringWrite bool, data []byte) (int, error) {
	index := len(sink.calls)
	sink.calls = append(sink.calls, goLeanFieldCall{stringWrite, bytes.Clone(data)})
	if index == sink.failAt {
		return 0, goLeanFieldError
	}
	return len(data), nil
}

func (sink *goLeanFieldSink) Write(data []byte) (int, error) { return sink.record(false, data) }
func (sink *goLeanFieldSink) WriteString(data string) (int, error) {
	return sink.record(true, []byte(data))
}

func TestGoLeanGzipHeaderFields(t *testing.T) {
	var rows strings.Builder
	render := func(z *Writer, sink *goLeanFieldSink, err error, payload []byte) {
		code := 0
		switch {
		case err == nil:
		case err == goLeanFieldError:
			code = 3
		case err.Error() == "gzip.Write: Extra data is too large":
			code = 1
		case err.Error() == "gzip.Write: non-Latin-1 header string":
			code = 2
		default:
			t.Fatal(err)
		}
		fmt.Fprintf(&rows, "%d ", code)
		for i, b := range z.buf {
			if i != 0 {
				rows.WriteByte(',')
			}
			fmt.Fprint(&rows, b)
		}
		for _, call := range sink.calls {
			fmt.Fprintf(&rows, " %t:%d:", call.stringWrite, len(call.data))
			for i, b := range call.data[:min(len(call.data), 2)] {
				if i != 0 {
					rows.WriteByte(',')
				}
				fmt.Fprint(&rows, b)
			}
			fmt.Fprintf(&rows, ":%t", bytes.Equal(call.data, payload))
		}
	}
	observe := func(failAt, length int, filler byte, text string) {
		sink := &goLeanFieldSink{failAt: failAt}
		z := Writer{w: sink, buf: [10]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}}
		data := bytes.Repeat([]byte{filler}, length)
		fmt.Fprintf(&rows, "%d %d %d", failAt, length, filler)
		for _, r := range text {
			fmt.Fprintf(&rows, " %d", r)
		}
		rows.WriteByte('|')
		err := z.writeBytes(data)
		var want []goLeanFieldCall
		if length <= 65535 {
			want = append(want, goLeanFieldCall{false, binary.LittleEndian.AppendUint16(nil, uint16(length))})
			if failAt != 0 {
				want = append(want, goLeanFieldCall{false, data})
			}
		}
		equal := func(a, b goLeanFieldCall) bool { return a.stringWrite == b.stringWrite && bytes.Equal(a.data, b.data) }
		if !slices.EqualFunc(sink.calls, want, equal) {
			t.Fatalf("extra length %d: unexpected callback sequence", length)
		}
		render(&z, sink, err, data)
		rows.WriteString(" / ")
		sink.calls = nil
		z.buf = [10]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		err = z.writeString(text)
		var payload []byte
		valid, ascii := true, true
		for _, r := range text {
			if r == 0 || r > 255 {
				valid = false
			}
			if r > 127 {
				ascii = false
			}
			payload = append(payload, byte(r))
		}
		want = nil
		if valid {
			want = append(want, goLeanFieldCall{ascii, payload})
			if failAt != 0 {
				want = append(want, goLeanFieldCall{false, []byte{0}})
			}
		}
		if !slices.EqualFunc(sink.calls, want, equal) {
			t.Fatalf("string %q: unexpected callback sequence", text)
		}
		render(&z, sink, err, payload)
		rows.WriteByte('\n')
	}
	for i, text := range []string{"", "plain", "café", "\xff", "\x00", "é\x00", "\u0100", "😀", "ÿ", "\u007f", "\u0080", "éa", "long text", "hi\x00there", "A"} {
		for _, failAt := range []int{-1, 0, 1, 2, 3} {
			observe(failAt, []int{0, 1, 255, 256, 65535, 65536, 65537}[i%7], byte(i), text)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			text := make([]rune, j%19)
			for i := range text {
				text[i] = rune(random.IntN(256))
			}
			if j%7 == 0 && len(text) > 0 {
				text[0] = 0x100
			}
			observe(j%4-1, j%41, byte(random.Uint32()), string(text))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GZIP_HEADER_FIELDS_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
