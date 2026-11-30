package jsontext

import (
	"bytes"
	"io"
	"testing"
)

func TestGoLeanEncoderFlushPolicy(t *testing.T) {
	var nilBuffer *bytes.Buffer
	writers := []io.Writer{nil, io.Discard, nilBuffer}
	need, avoid := 0, 0
	for capacity := 0; capacity <= 128; capacity++ {
		buf := make([]byte, capacity)
		for size := 0; size <= capacity; size++ {
			for depth := 1; depth <= 2; depth++ {
				for _, writer := range writers {
					var e encoderState
					e.Buf, e.wr = buf[:size], writer
					e.Tokens.Stack = make([]stateEntry, depth-1)
					want := writer != nil && (depth == 1 || size*4 > capacity*3)
					if got := e.NeedFlush(); got != want {
						t.Fatalf("capacity %d size %d depth %d writer %T: %t, expected %t", capacity, size, depth, writer, got, want)
					}
					need++
				}
			}
		}
	}
	const obj = stateEntry(1) << 63
	checkAvoid := func(last stateEntry, data []byte, want bool) {
		t.Helper()
		var e encoderState
		e.Tokens.Last, e.Buf = last, data
		if got := e.avoidFlush(); got != want {
			t.Fatalf("last %x data %q: %t, expected %t", last, data, got, want)
		}
		avoid++
	}
	for a := range 256 {
		for b := range 256 {
			pair := string([]byte{byte(a), byte(b)})
			checkAvoid(obj|2, []byte("value"+pair), pair == "ll" || pair == `""` || pair == "{}" || pair == "[]")
		}
	}
	for _, last := range []stateEntry{0, 1, obj, obj | 1, obj | 2, obj | 3} {
		for _, data := range []string{"", "l", "[", "ll", "[]", "a]", "qqllx"} {
			want := last == 0 || last == obj || last == obj|1 || last == obj|3 || last == obj|2 && (data == "ll" || data == "[]")
			checkAvoid(last, []byte(data), want)
		}
	}
	t.Logf("%d flush threshold cases and %d suppression cases passed", need, avoid)
}
