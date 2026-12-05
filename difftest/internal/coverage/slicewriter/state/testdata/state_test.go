package slicewriter

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func TestGoLeanSliceWriterState(t *testing.T) {
	var rows strings.Builder
	render := func(data []byte) {
		for i, b := range data {
			if i != 0 {
				rows.WriteByte(',')
			}
			fmt.Fprint(&rows, b)
		}
	}
	observe := func(start int64, shift int64, whence, capacity int, initial, source []byte) {
		s := WriteSeeker{payload: bytes.Clone(initial), off: start}
		position, err := s.Seek(shift, whence)
		code := 0
		var invalid int64
		var wantMessage string
		switch whence {
		case io.SeekStart:
			invalid = shift
		case io.SeekCurrent:
			invalid = start + shift
		case io.SeekEnd:
			invalid = int64(len(initial)) + shift
		default:
			code = 2
			invalid = int64(whence)
			wantMessage = fmt.Sprintf("unsupported seek mode %d", whence)
		}
		if code == 0 && (invalid < 0 || invalid > int64(len(initial))) {
			code = 1
			wantMessage = fmt.Sprintf("invalid seek: new offset %d (out of range [0 %d]", invalid, len(initial))
		}
		if code == 0 {
			invalid = 0
		}
		if (err != nil) != (code != 0) || (err != nil && err.Error() != wantMessage) {
			t.Fatalf("seek from %d by %d whence %d: error=%v want %q", start, shift, whence, err, wantMessage)
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d", start, shift, whence, capacity, len(initial))
		for _, data := range [][]byte{initial, source} {
			for _, b := range data {
				fmt.Fprintf(&rows, " %d", b)
			}
		}
		fmt.Fprintf(&rows, "|%d %d %d %d", position, code, invalid, s.off)
		if !bytes.Equal(s.BytesWritten(), initial) {
			t.Fatal("Seek changed bytes")
		}
		rd := WriteSeeker{payload: bytes.Clone(initial), off: s.off}
		n, err := s.Write(source)
		if err != nil || n != len(source) {
			t.Fatalf("Write returned (%d,%v)", n, err)
		}
		got := s.BytesWritten()
		if len(got) > 0 && &got[0] != &s.payload[0] {
			t.Fatal("BytesWritten returned a copy")
		}
		fmt.Fprintf(&rows, " / %d %d:", n, s.off)
		render(got)
		destination := bytes.Repeat([]byte{165}, capacity)
		m, err := rd.Read(destination)
		if err != nil {
			t.Fatalf("Read returned %v", err)
		}
		fmt.Fprintf(&rows, " / %d %d:", m, rd.off)
		render(destination)
		rows.WriteByte('\n')
	}
	for i, initial := range [][]byte{nil, {1}, {1, 2, 3}} {
		for mode := -1; mode <= 3; mode++ {
			for _, shift := range []int64{math.MinInt64, -1, 0, 1, 3, math.MaxInt64} {
				observe(int64(i), shift, mode, i, initial, []byte{9, 8})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			initial, source := make([]byte, j%19), make([]byte, j%13)
			for _, data := range [][]byte{initial, source} {
				for i := range data {
					data[i] = byte(random.Uint32())
				}
			}
			shift := int64(random.Uint64())
			if j%2 == 0 {
				shift = int64(random.IntN(21)) - 10
			}
			observe(int64(random.IntN(len(initial)+1)), shift, j%5-1, j%17, initial, source)
		}
	}
	// Repeated reads at EOF make no progress and report no error.
	var empty WriteSeeker
	for range 3 {
		if n, err := empty.Read(make([]byte, 1)); n != 0 || err != nil {
			t.Fatalf("end-of-slice read returned (%d,%v)", n, err)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_SLICEWRITER_STATE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
