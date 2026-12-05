package slicereader

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"unsafe"
)

func TestGoLeanSliceReaderState(t *testing.T) {
	var rows strings.Builder
	render := func(data []byte) {
		for i, b := range data {
			if i != 0 {
				rows.WriteByte(',')
			}
			fmt.Fprint(&rows, b)
		}
	}
	observe := func(ro bool, start, shift int64, whence, capacity int, length int64, data []byte) {
		flag := 0
		if ro {
			flag = 1
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d %d", flag, start, shift, whence, capacity, length)
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
		r := NewReader(data, ro)
		if r.readonly != ro || r.Offset() != 0 || !bytes.Equal(r.b, data) ||
			(len(data) > 0 && &r.b[0] != &data[0]) {
			t.Fatal("NewReader initialized the wrong fields")
		}
		fmt.Fprintf(&rows, "|%d %t", r.Offset(), r.readonly)
		r.off = start
		position, err := r.Seek(shift, whence)
		code := 0
		var attempted int64
		switch whence {
		case io.SeekStart:
			attempted = shift
		case io.SeekCurrent:
			attempted = start + shift
		case io.SeekEnd:
			attempted = int64(len(data)) + shift
		default:
			code = 2
			attempted = int64(whence)
		}
		if code == 0 && (attempted < 0 || attempted > int64(len(data))) {
			code = 1
		}
		want := ""
		switch code {
		case 1:
			want = fmt.Sprintf("invalid seek: new offset %d (out of range [0 %d]", attempted, len(data))
		case 2:
			want = fmt.Sprintf("unsupported seek mode %d", whence)
		default:
			attempted = 0
		}
		if (err != nil) != (code != 0) || (err != nil && err.Error() != want) {
			t.Fatalf("error=%v, want %q", err, want)
		}
		fmt.Fprintf(&rows, " / %d %d %d %d", position, code, attempted, r.Offset())
		at := r.Offset()
		destination := bytes.Repeat([]byte{165}, capacity)
		n, err := r.Read(destination)
		if err != nil {
			t.Fatalf("Read error %v", err)
		}
		fmt.Fprintf(&rows, " / %d %d:", n, r.Offset())
		render(destination)
		rows.WriteString(" / ")
		operations := []func() uint64{func() uint64 { return uint64(r.ReadUint8()) },
			func() uint64 { return uint64(r.ReadUint32()) }, r.ReadUint64, r.ReadULEB128}
		for i, operation := range operations {
			if i != 0 {
				rows.WriteByte(' ')
			}
			r.off = at
			func() {
				defer func() {
					if recover() != nil {
						fmt.Fprintf(&rows, "%d:panic", r.Offset())
					}
				}()
				value := operation()
				fmt.Fprintf(&rows, "%d:%d", r.Offset(), value)
			}()
		}
		rows.WriteString(" / ")
		r.off = at
		func() {
			defer func() {
				if recover() != nil {
					fmt.Fprintf(&rows, "%d:panic", r.Offset())
				}
			}()
			text := r.ReadString(length)
			aliases := len(text) > 0 && unsafe.StringData(text) == &data[at]
			fmt.Fprintf(&rows, "%d:%t:", r.Offset(), aliases)
			render([]byte(text))
		}()
		rows.WriteString(" / ")
		view := toString(data)
		if len(data) > 0 && unsafe.StringData(view) != &data[0] {
			t.Fatal("toString copied the input")
		}
		render([]byte(view))
		rows.WriteByte('\n')
	}
	for i, data := range [][]byte{nil, {0}, {0x80}, {0xff, 0x01}, bytes.Repeat([]byte{0xff}, 11),
		{0xfe, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01}} {
		for whence := -1; whence <= 3; whence++ {
			for _, shift := range []int64{math.MinInt64, -1, 0, 1, 7, math.MaxInt64} {
				observe(i%2 == 0, 0, shift, whence, i, int64(i)-1, data)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			data := make([]byte, j%19)
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			shift := int64(random.Uint64())
			if j%2 == 0 {
				shift = int64(random.IntN(21)) - 10
			}
			observe(j%3 != 0, int64(random.IntN(len(data)+1)), shift, j%5-1, j%17, int64(j%17)-1, data)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_SLICEREADER_STATE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
