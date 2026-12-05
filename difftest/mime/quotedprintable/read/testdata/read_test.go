package quotedprintable

import (
	"bufio"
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

var goLeanReaderFailure = errors.New("scripted reader failure")

type goLeanReaderSource struct {
	*bytes.Reader
	terminal error
	calls    int
}

func (source *goLeanReaderSource) Read(p []byte) (int, error) {
	source.calls++
	n, err := source.Reader.Read(p)
	if err == io.EOF {
		err = source.terminal
	}
	return n, err
}

func TestGoLeanQuotedPrintableRead(t *testing.T) {
	var rows strings.Builder
	render := func(data []byte) {
		fmt.Fprint(&rows, len(data))
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
	}
	code := func(err error) int {
		switch err {
		case nil:
			return 0
		case io.EOF:
			return 1
		case goLeanReaderFailure:
			return 2
		case bufio.ErrBufferFull:
			return 3
		case io.ErrUnexpectedEOF:
			return 5
		}
		msg := err.Error()
		if strings.HasPrefix(msg, "quotedprintable: invalid bytes after =: ") {
			return 4
		}
		for prefix, offset := range map[string]int{
			"quotedprintable: invalid hex byte 0x":       256,
			"quotedprintable: invalid unescaped byte 0x": 512,
		} {
			if value, ok := strings.CutPrefix(msg, prefix); ok {
				if b, e := strconv.ParseUint(strings.TrimSuffix(value, " in body"), 16, 8); e == nil {
					return offset + int(b)
				}
			}
		}
		t.Fatalf("unexpected error %v", err)
		return -1
	}
	observe := func(terminal, capacity int, data []byte) {
		source := &goLeanReaderSource{Reader: bytes.NewReader(data), terminal: io.EOF}
		if terminal == 2 {
			source.terminal = goLeanReaderFailure
		}
		reader := NewReader(source)
		if reader.br == nil || reader.br.Size() != 4096 || reader.rerr != nil || len(reader.line) != 0 || source.calls != 0 {
			t.Fatal("NewReader initialized the wrong fields")
		}
		fmt.Fprintf(&rows, "%d %d", terminal, capacity)
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
		rows.WriteByte('|')
		for i, size := range []int{capacity, 0, capacity + 1, capacity, capacity + 2} {
			if i != 0 {
				rows.WriteString(" | ")
			}
			destination := bytes.Repeat([]byte{165}, size)
			n, err := reader.Read(destination)
			fmt.Fprintf(&rows, "%d %d %d ", n, code(err), code(reader.rerr))
			render(reader.line)
			rows.WriteString(" / ")
			render(destination)
		}
		rows.WriteByte('\n')
	}
	for _, data := range [][]byte{nil, []byte("=20"), []byte("abc=\r\ndef"), []byte("abc=\ndef"),
		[]byte("abc="), []byte("="), []byte("=\r"), []byte("=Q"), []byte("abc \t\r\n"),
		[]byte{0, 127, 128, 255}, bytes.Repeat([]byte{'a'}, 4096), bytes.Repeat([]byte{'='}, 4097)} {
		for _, terminal := range []int{1, 2} {
			for _, capacity := range []int{0, 1, 16} {
				observe(terminal, capacity, data)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			data := make([]byte, j%31)
			for i := range data {
				data[i] = []byte{'a', 'F', '0', '\r', '\n', '\t', ' ', '=', byte(random.Uint32())}[random.IntN(9)]
			}
			observe(1+j%2, random.IntN(18), data)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_QUOTEDPRINTABLE_READ_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
