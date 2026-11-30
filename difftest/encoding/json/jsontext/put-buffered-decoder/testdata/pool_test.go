package jsontext

import (
	"bytes"
	"io"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"testing"
)

func TestGoLeanPutBufferedDecoder(t *testing.T) {
	t.Run("helper", func(t *testing.T) {
		checkPutBufferedDecoder(t, putBufferedDecoder)
	})
	t.Run("export", func(t *testing.T) {
		checkPutBufferedDecoder(t, (export{}).PutBufferedDecoder)
	})
}

func checkPutBufferedDecoder(t *testing.T, put func(*Decoder)) {
	t.Helper()
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	original := bufferedDecoderPool
	t.Cleanup(func() { bufferedDecoderPool = original })
	bufferedDecoderPool = &sync.Pool{New: func() any { return new(Decoder) }}

	t.Run("nil decoder", func(t *testing.T) {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Error("expected a runtime panic")
			}
		}()
		put(nil)
	})
	if len(bufferedDecoderPool.Get().(*Decoder).s.buf) != 0 {
		t.Fatal("unexpected buffer after panic")
	}

	for mode, buf := range [][]byte{nil, {}, make([]byte, 1, 8), {42, 42}} {
		for reader, rd := range []io.Reader{nil, strings.NewReader("x"), bytes.NewBufferString("x")} {
			for _, offset := range []int64{-9, 0, 91} {
				d := new(Decoder)
				d.s.buf, d.s.rd, d.s.baseOffset = buf, rd, offset
				d.s.prevStart, d.s.prevEnd = 1, 2
				put(d)
				if got := bufferedDecoderPool.Get(); got != d || d.s.buf != nil ||
					d.s.rd != rd || d.s.baseOffset != offset || d.s.prevStart != 1 || d.s.prevEnd != 2 {
					t.Fatalf("mode %d reader %d offset %d: unexpected pool insertion or state", mode, reader, offset)
				}
			}
		}
	}
}
