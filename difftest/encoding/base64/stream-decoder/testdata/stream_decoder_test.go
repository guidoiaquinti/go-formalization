package base64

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

var goLeanStreamFailure = errors.New("scripted decoder source failure")

type goLeanStreamSource struct {
	remaining []byte
	chunk     int
	calls     int
	terminal  error
}

func (source *goLeanStreamSource) Read(p []byte) (int, error) {
	source.calls++
	n := copy(p[:min(len(p), source.chunk)], source.remaining)
	source.remaining = source.remaining[n:]
	if len(source.remaining) == 0 {
		return n, source.terminal
	}
	return n, nil
}

func TestGoLeanBase64StreamDecoder(t *testing.T) {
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
		case io.ErrUnexpectedEOF:
			return 2
		case goLeanStreamFailure:
			return 3
		}
		if offset, ok := err.(CorruptInputError); ok {
			return int(offset) + 4
		}
		t.Fatalf("unexpected error %v", err)
		return -1
	}
	observe := func(raw, chunk, terminal, size int, data []byte) {
		enc := []*Encoding{StdEncoding, RawStdEncoding}[raw]
		underlying := &goLeanStreamSource{remaining: data, chunk: chunk, terminal: io.EOF}
		if terminal == 3 {
			underlying.terminal = goLeanStreamFailure
		}
		stream := NewDecoder(enc, underlying).(*decoder)
		filter, ok := stream.r.(*newlineFilteringReader)
		if !ok || filter.wrapped != underlying || stream.enc != enc ||
			stream.err != nil || stream.readErr != nil || stream.nbuf != 0 || len(stream.out) != 0 ||
			underlying.calls != 0 {
			t.Fatal("NewDecoder initialized the wrong stream")
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d", strconv.IntSize/64, raw, chunk, terminal, size)
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
		rows.WriteByte('|')
		for j, length := range []int{size, 0, size + 1, size} {
			p := bytes.Repeat([]byte{165}, length)
			n, err := stream.Read(p)
			if j != 0 {
				rows.WriteString(" | ")
			}
			fmt.Fprintf(&rows, "%d %d %d %d %d ", n, code(err), underlying.calls, code(stream.readErr), code(stream.err))
			render(stream.buf[:stream.nbuf])
			rows.WriteString(" / ")
			render(stream.out)
			rows.WriteString(" / ")
			render(p)
		}
		rows.WriteByte('\n')
	}
	for raw := range 2 {
		for _, data := range []string{"", "Zg", "Zg==", "Zm9v", "AA==!", "\r\nAAAA", "AAAAAAAAAAAA", "\r\n"} {
			for _, size := range []int{0, 1, 16} {
				observe(raw, 4, 1, size, []byte(data))
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/=\r\n!"
		for j := range 17000 {
			data := make([]byte, j%25)
			for i := range data {
				data[i] = alphabet[random.IntN(len(alphabet))]
			}
			observe(j%2, 1+random.IntN(10), 1+2*(j%3/2), random.IntN(21), data)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_BASE64_STREAM_DECODER_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
