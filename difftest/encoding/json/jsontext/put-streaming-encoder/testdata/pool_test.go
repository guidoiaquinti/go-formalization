package jsontext

import (
	"bytes"
	"io"
	"runtime"
	"runtime/debug"
	"sync"
	"testing"
)

func TestGoLeanPutStreamingEncoder(t *testing.T) {
	t.Run("helper", func(t *testing.T) {
		checkPutStreamingEncoder(t, putStreamingEncoder)
	})
	t.Run("export", func(t *testing.T) {
		checkPutStreamingEncoder(t, (export{}).PutStreamingEncoder)
	})
}

func checkPutStreamingEncoder(t *testing.T, put func(*Encoder)) {
	t.Helper()
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	oldBytes, oldStreaming := bytesBufferEncoderPool, streamingEncoderPool
	t.Cleanup(func() { bytesBufferEncoderPool, streamingEncoderPool = oldBytes, oldStreaming })
	bytesBufferEncoderPool, streamingEncoderPool = new(sync.Pool), new(sync.Pool)
	t.Run("nil encoder", func(t *testing.T) {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Error("expected a runtime panic")
			}
		}()
		put(nil)
	})
	if bytesBufferEncoderPool.Get() != nil || streamingEncoderPool.Get() != nil {
		t.Fatal("nil encoder was pooled")
	}
	makeBuffer := func(capacity int) []byte {
		if capacity < 0 {
			return nil
		}
		b := make([]byte, 0, capacity)
		if capacity > 0 {
			b[:1][0] = 42
		}
		return b
	}
	sameStorage := func(a, b []byte) bool {
		return (a == nil) == (b == nil) && len(a) == len(b) && cap(a) == cap(b) &&
			(cap(a) == 0 || &a[:1][0] == &b[:1][0] && a[:1][0] == 42)
	}
	var typedNil *bytes.Buffer
	capacities := []int{-1, 0, 1, 65535, 65536, 65537}
	for writer, wr := range []io.Writer{nil, io.Discard, new(bytes.Buffer), typedNil} {
		for _, output := range capacities {
			for _, scratch := range capacities {
				out, aux := makeBuffer(output), makeBuffer(scratch)
				e := new(Encoder)
				e.s.wr, e.s.Buf, e.s.availBuffer, e.s.baseOffset = wr, out, aux, 29
				put(e)
				var wantBytes, wantStreaming any
				if writer >= 2 {
					wantBytes = e
				} else {
					wantStreaming = e
				}
				if writer >= 2 || output > 65536 {
					out = nil
				}
				if scratch > 65536 {
					aux = nil
				}
				if bytesBufferEncoderPool.Get() != wantBytes || streamingEncoderPool.Get() != wantStreaming ||
					e.s.wr != nil || e.s.baseOffset != 29 || !sameStorage(e.s.Buf, out) || !sameStorage(e.s.availBuffer, aux) {
					t.Fatalf("writer %d output %d scratch %d: incorrect pool return", writer, output, scratch)
				}
			}
		}
	}
}
