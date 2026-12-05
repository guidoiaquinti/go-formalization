package lzw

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

var errTestDecodeSource = errors.New("test code source")
var decodeEvents []int
var decodeConsumed int

func nextDecodeCode(_ *Reader) (uint16, error) {
	if len(decodeEvents) == 0 {
		panic("fixture omitted its final code event")
	}
	c := decodeEvents[0]
	decodeEvents = decodeEvents[1:]
	decodeConsumed++
	switch c {
	case -1:
		return 0, io.EOF
	case -2:
		return 0, errTestDecodeSource
	default:
		return uint16(c), nil
	}
}

func decodeError(t *testing.T, err error) string {
	switch err {
	case nil:
		return "ok"
	case io.EOF:
		return "EOF"
	case io.ErrUnexpectedEOF:
		return "unexpectedEOF"
	case errTestDecodeSource:
		return "source"
	case errClosed:
		return "closed"
	default:
		if err.Error() == "lzw: invalid code" {
			return "invalid"
		}
		t.Fatalf("unexpected decode error %v", err)
		return ""
	}
}

func decodeBytes(data []byte) string {
	var out strings.Builder
	out.WriteByte('[')
	for i, b := range data {
		if i > 0 {
			out.WriteByte(',')
		}
		out.WriteString(strconv.Itoa(int(b)))
	}
	out.WriteByte(']')
	return out.String()
}

func describeDecoder(t *testing.T, r *Reader) string {
	return fmt.Sprintf("%d %d %d %d %d %s %s", decodeConsumed, r.width, r.hi, r.overflow, r.last,
		decodeError(t, r.err), decodeBytes(r.toRead))
}

func decodeCase(t *testing.T, rows *strings.Builder, width, request, mode int, events []int, want []byte, terminal string) {
	t.Helper()
	appendRow := func(op int, observation string) {
		fmt.Fprintf(rows, "%d %d %d %d", op, width, request, mode)
		for _, c := range events {
			fmt.Fprintf(rows, " %d", c)
		}
		fmt.Fprintf(rows, "|%s\n", observation)
	}
	setup := func() Reader {
		var r Reader
		r.init(nil, LSB, width)
		r.read = nextDecodeCode
		decodeEvents, decodeConsumed = events, 0
		return r
	}
	decoder := setup()
	decoder.decode()
	if decoder.o != 0 || !bytes.Equal(decoder.toRead, want) || decodeError(t, decoder.err) != terminal {
		t.Fatalf("width=%d events=%v: decode produced %v, %v; want %v, %s", width, events, decoder.toRead, decoder.err, want, terminal)
	}
	appendRow(0, describeDecoder(t, &decoder))
	r := setup()
	expected, expectedError := want, terminal
	switch mode {
	case 1:
		r.err, r.toRead = errClosed, []byte{7, 42}
		expected, expectedError = []byte{7, 42}, "closed"
	case 2:
		r.err = errClosed
		expected, expectedError = nil, "closed"
	}
	dst := bytes.Repeat([]byte{0xa5}, request)
	n, err := r.Read(dst)
	count := min(request, len(expected))
	if len(expected) != 0 {
		expectedError = "ok"
	}
	if n != count || decodeError(t, err) != expectedError || !bytes.Equal(dst[:n], expected[:count]) ||
		!bytes.Equal(r.toRead, expected[count:]) {
		t.Fatalf("width=%d mode=%d request=%d: Read produced %v, %v, pending %v", width, mode, request, dst[:n], err, r.toRead)
	}
	for _, b := range dst[n:] {
		if b != 0xa5 {
			t.Fatal("Read changed the destination beyond the copied bytes")
		}
	}
	if mode != 0 && decodeConsumed != 0 {
		t.Fatal("Read called the code reader despite pending output or a stored error")
	}
	appendRow(1, fmt.Sprintf("%s %s %s", decodeBytes(dst[:n]), decodeError(t, err), describeDecoder(t, &r)))
}

type decodePlainReader struct{ io.Reader }

func privateReaderCase(t *testing.T, rows *strings.Builder, kind, order, width int) {
	source := bytes.NewReader([]byte{99})
	var input io.Reader
	switch kind {
	case 1:
		input = source
	case 2:
		input = decodePlainReader{source}
	}
	r := newReader(input, Order(order), width)
	if r == nil {
		t.Fatal("newReader returned a nil pointer")
	}
	sourceID := 0
	switch value := r.r.(type) {
	case nil:
	case *bytes.Reader:
		if value != source {
			t.Fatal("newReader changed byte-reader identity")
		}
		sourceID = 1
	case *bufio.Reader:
		b, err := value.ReadByte()
		if b != 99 || err != nil {
			t.Fatalf("newReader buffering returned %d, %v", b, err)
		}
		sourceID = 2
	default:
		t.Fatalf("newReader attached unexpected source %T", value)
	}
	impl := 0
	if r.read != nil {
		impl = order + 1
		b := []byte{16, 0}
		r.r = bytes.NewReader(b)
		code, err := r.read(r)
		want := uint16(16) & (1<<r.width - 1)
		if order == 1 {
			want = 4096 >> (16 - r.width)
		}
		if err != nil || code != want {
			t.Fatalf("selected bit reader returned %d, %v, want %d", code, err, want)
		}
	}
	errText := "ok"
	if r.err != nil {
		errText = r.err.Error()
	}
	fmt.Fprintf(rows, "2 %d %d %d|%d %d %d %d %d %d %d %d %d %s\n",
		kind, order, width, sourceID, impl, r.litWidth, r.width, r.clear, r.eof, r.hi, r.overflow, r.last, errText)
}

func TestGoLeanLZWReaderDecode(t *testing.T) {
	var rows strings.Builder
	for kind := range 3 {
		for order := -1; order <= 2; order++ {
			for width := -1; width <= 10; width++ {
				privateReaderCase(t, &rows, kind, order, width)
			}
		}
	}
	boundary := 0
	for width := 2; width <= 8; width++ {
		clear := 1 << width
		eof := clear + 1
		for request := 0; request <= 5; request++ {
			for mode := range 3 {
				for _, c := range []struct {
					events   []int
					want     []byte
					terminal string
				}{
					{[]int{eof}, nil, "EOF"},
					{[]int{-1}, nil, "unexpectedEOF"},
					{[]int{1, -2}, []byte{1}, "source"},
					{[]int{1, clear + 3}, []byte{1}, "invalid"},
					{[]int{0, 1, clear + 2, eof}, []byte{0, 1, 0, 1}, "EOF"},
					{[]int{1, clear + 2, eof}, []byte{1, 1, 1}, "EOF"},
					{[]int{1, clear + 2, clear + 3, clear + 4, eof}, bytes.Repeat([]byte{1}, 10), "EOF"},
					{[]int{0, 1, clear + 2, clear + 3, clear + 4, eof}, []byte{0, 1, 0, 1, 1, 0, 0, 1, 1}, "EOF"},
					{[]int{1, 1, clear, 2, eof}, []byte{1, 1, 2}, "EOF"},
				} {
					decodeCase(t, &rows, width, request, mode, c.events, c.want, c.terminal)
					boundary++
				}
			}
		}
	}
	flush := make([]int, 4100)
	flush[len(flush)-1] = -1
	decodeCase(t, &rows, 8, 7, 0, flush, make([]byte, 4096), "ok")
	boundary++
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			width := 2 + rng.IntN(7)
			clear := 1 << width
			var stream [20]int
			events := stream[:0]
			var want, previous []byte
			// The oracle stores fully expanded byte strings. It never uses the
			// reader's prefix and suffix tables or its backward expansion.
			entries := make([][]byte, 0, len(stream))
			for range rng.IntN(20) {
				if rng.IntN(5) == 0 {
					events = append(events, clear)
					entries = entries[:0]
					previous = nil
					continue
				}
				var expansion []byte
				if previous != nil && rng.IntN(2) == 0 {
					index := rng.IntN(len(entries) + 1)
					events = append(events, clear+2+index)
					if index == len(entries) {
						expansion = append(bytes.Clone(previous), previous[0])
					} else {
						expansion = entries[index]
					}
				} else {
					literal := rng.IntN(clear)
					events = append(events, literal)
					expansion = []byte{byte(literal)}
				}
				want = append(want, expansion...)
				if previous != nil {
					entries = append(entries, append(bytes.Clone(previous), expansion[0]))
				}
				previous = expansion
			}
			terminal := "EOF"
			switch rng.IntN(3) {
			case 0:
				events = append(events, clear+1)
			case 1:
				events = append(events, -1)
				terminal = "unexpectedEOF"
			case 2:
				events = append(events, -2)
				terminal = "source"
			}
			decodeCase(t, &rows, width, rng.IntN(24), rng.IntN(3), events, want, terminal)
		}
	}
	t.Logf("144 constructors and %d boundary + 51,000 seeded profiles for each of decode and Read", boundary)
	if err := os.WriteFile(os.Getenv("GOLEAN_LZW_READER_DECODE"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
