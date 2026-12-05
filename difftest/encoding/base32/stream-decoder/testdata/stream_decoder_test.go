package base32

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"runtime"
	"strings"
	"testing"
)

var goLeanStreamFailure = errors.New("scripted decoder source failure")

type goLeanStreamSource struct {
	remaining     []byte
	chunk         int
	calls         int
	emptyRequests int
	terminal      error
}

func (source *goLeanStreamSource) Read(p []byte) (int, error) {
	source.calls++
	if len(p) == 0 && len(source.remaining) > 0 {
		source.emptyRequests++
		return 0, io.ErrNoProgress
	}
	n := copy(p[:min(len(p), source.chunk)], source.remaining)
	source.remaining = source.remaining[n:]
	if len(source.remaining) == 0 {
		return n, source.terminal
	}
	return n, nil
}

func TestGoLeanBase32StreamDecoder(t *testing.T) {
	var rows strings.Builder
	encodings := []*Encoding{StdEncoding, StdEncoding.WithPadding(NoPadding)}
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
		case io.ErrNoProgress:
			return 1000
		}
		if offset, ok := err.(CorruptInputError); ok {
			return int(offset) + 4
		}
		t.Fatalf("unexpected error %v", err)
		return -1
	}
	// Represent the pinned slice-bounds panic as its own observable outcome.
	read := func(stream *decoder, p []byte) (n int, outcome int) {
		defer func() {
			if failure := recover(); failure != nil {
				limit := min(1024, max(8, (len(p)+4)/5*8))
				if _, ok := failure.(runtime.Error); !ok || stream.nbuf <= limit ||
					!strings.Contains(fmt.Sprint(failure), "slice bounds out of range") {
					panic(failure)
				}
				outcome = 1001
			}
		}()
		n, err := stream.Read(p)
		return n, code(err)
	}
	observe := func(raw, chunk, terminal, size int, data []byte) {
		enc := encodings[raw]
		underlying := &goLeanStreamSource{remaining: data, chunk: chunk, terminal: io.EOF}
		if terminal == 3 {
			underlying.terminal = goLeanStreamFailure
		}
		stream := NewDecoder(enc, underlying).(*decoder)
		filter, ok := stream.r.(*newlineFilteringReader)
		if !ok || filter.wrapped != underlying || stream.enc != enc ||
			stream.err != nil || stream.nbuf != 0 || len(stream.out) != 0 ||
			underlying.calls != 0 {
			t.Fatal("NewDecoder initialized the wrong stream")
		}
		fmt.Fprintf(&rows, "%d %d %d %d", raw, chunk, terminal, size)
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
		rows.WriteByte('|')
		direct := *underlying
		var encoded [12]byte
		nEncoded, errEncoded := readEncodedData(&direct, encoded[:], size%9, raw == 0)
		fmt.Fprintf(&rows, "%d %d ", code(errEncoded), direct.calls)
		render(encoded[:nEncoded])
		for _, length := range []int{size, 0, size + 1, size} {
			p := bytes.Repeat([]byte{165}, length)
			n, outcome := read(stream, p)
			rows.WriteString(" | ")
			fmt.Fprintf(&rows, "%d %d %d %d %t ", n, outcome, underlying.calls, code(stream.err), stream.end)
			render(stream.buf[:stream.nbuf])
			rows.WriteString(" / ")
			render(stream.out)
			rows.WriteString(" / ")
			render(p)
		}
		rows.WriteByte('\n')
	}
	// Stop the no-progress loop at the first zero-length source request.
	probe := &goLeanStreamSource{remaining: []byte("AAAAAAAAAAAAAA"), chunk: 4, terminal: io.EOF}
	raw := NewDecoder(encodings[1], probe)
	for _, capacity := range []int{2, 0, 3} {
		raw.Read(make([]byte, capacity))
	}
	if n, err := raw.Read(make([]byte, 2)); n != 2 || err != nil ||
		probe.emptyRequests != 1 || string(probe.remaining) != "AA" {
		t.Fatalf("no-progress witness: got (%d,%v), empty requests=%d remaining=%q", n, err,
			probe.emptyRequests, probe.remaining)
	}
	observe(1, 5, 1, 5, []byte("AAAAAAAAAAAAAAAAAAAAAA"))
	for raw := range 2 {
		for _, data := range []string{"", "MY", "MY======", "MZXW6YTB", "MY======!", "\r\nAAAA", "AAAAAAAAAAAAAAAA", "\r\n"} {
			for _, size := range []int{0, 1, 16} {
				observe(raw, 4, 1, size, []byte(data))
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567=\r\n!"
		for j := range 17000 {
			data := make([]byte, j%25)
			for i := range data {
				data[i] = alphabet[random.IntN(len(alphabet))]
			}
			observe(j%2, 1+random.IntN(10), 1+2*(j%3/2), random.IntN(21), data)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_BASE32_STREAM_DECODER_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
