package base32

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

var goLeanWriterError = errors.New("scripted writer failure")

type goLeanWriter struct {
	calls  [][]byte
	failAt int
	short  bool
}

func (writer *goLeanWriter) Write(data []byte) (int, error) {
	call := len(writer.calls)
	writer.calls = append(writer.calls, bytes.Clone(data))
	if call == writer.failAt {
		return 0, goLeanWriterError
	}
	if writer.short {
		return len(data) - 1, nil
	}
	return len(data), nil
}

func TestGoLeanBase32StreamEncoder(t *testing.T) {
	var rows strings.Builder
	encodings := []*Encoding{StdEncoding, StdEncoding.WithPadding(NoPadding)}
	render := func(data []byte) {
		fmt.Fprint(&rows, len(data))
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
	}
	observe := func(raw, failAt, split int, short bool, input []byte) {
		encoding := encodings[raw]
		writer := &goLeanWriter{failAt: failAt, short: short}
		stream := NewEncoder(encoding, writer).(*encoder)
		if stream.enc != encoding || stream.w != writer || stream.nbuf != 0 ||
			stream.err != nil || len(writer.calls) != 0 {
			t.Fatal("NewEncoder initialized the wrong state")
		}
		fmt.Fprintf(&rows, "%d %d %d", raw, failAt, split)
		for _, b := range input {
			fmt.Fprintf(&rows, " %d", b)
		}
		rows.WriteByte('|')
		step := func(n int, err error) {
			if err != stream.err || (err != nil && err != goLeanWriterError) {
				t.Fatalf("unexpected stream error %v", err)
			}
			fmt.Fprintf(&rows, "%d %t ", n, err != nil)
			render(stream.buf[:stream.nbuf])
			fmt.Fprintf(&rows, " %d", len(writer.calls))
		}
		n, err := stream.Write(input[:split])
		step(n, err)
		rows.WriteString(" / ")
		n, err = stream.Write(input[split:])
		step(n, err)
		rows.WriteString(" / ")
		step(0, stream.Close())
		rows.WriteString(" / ")
		step(0, stream.Close())
		for _, call := range writer.calls {
			rows.WriteString(" / ")
			render(call)
		}
		rows.WriteByte('\n')
		if failAt < 0 && !bytes.Equal(bytes.Join(writer.calls, nil), []byte(encoding.EncodeToString(input))) {
			t.Fatalf("stream output differs from direct encoding, length=%d raw=%d short=%t", len(input), raw, short)
		}
	}
	for raw := range 2 {
		for _, n := range []int{0, 1, 4, 5, 6, 639, 640, 641, 644, 1279, 1280, 1281} {
			for _, fail := range []int{-1, 0, 1} {
				data := make([]byte, n)
				for i := range data {
					data[i] = byte(i * 7)
				}
				observe(raw, fail, 0, false, data)
				observe(raw, fail, min(n, 1), true, data)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			data := make([]byte, j%25)
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			observe(j%2, j%5-1, random.IntN(len(data)+1), j%3 == 0, data)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_BASE32_STREAM_ENCODER_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
