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

func TestGoLeanPutStreamingDecoder(t *testing.T) {
	t.Run("helper", func(t *testing.T) {
		checkPutStreamingDecoder(t, putStreamingDecoder)
	})
	t.Run("export", func(t *testing.T) {
		checkPutStreamingDecoder(t, (export{}).PutStreamingDecoder)
	})
}

func checkPutStreamingDecoder(t *testing.T, put func(*Decoder)) {
	t.Helper()
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	oldBytes, oldStreaming := bytesBufferDecoderPool, streamingDecoderPool
	t.Cleanup(func() {
		bytesBufferDecoderPool, streamingDecoderPool = oldBytes, oldStreaming
	})
	bytesBufferDecoderPool, streamingDecoderPool = new(sync.Pool), new(sync.Pool)
	t.Run("nil decoder", func(t *testing.T) {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Error("expected a runtime panic")
			}
		}()
		put(nil)
	})
	if bytesBufferDecoderPool.Get() != nil || streamingDecoderPool.Get() != nil {
		t.Fatal("nil decoder was pooled")
	}
	var typedNil *bytes.Buffer
	for reader, rd := range []io.Reader{nil, strings.NewReader("x"), bytes.NewBufferString("x"), typedNil} {
		for _, capacity := range []int{-1, 0, 1, 65535, 65536, 65537} {
			var buf []byte
			if capacity >= 0 {
				buf = make([]byte, min(1, capacity), capacity)
				if len(buf) > 0 {
					buf[0] = 42
				}
			}
			d := new(Decoder)
			d.s.rd, d.s.buf, d.s.baseOffset = rd, buf, 29
			put(d)
			fromBytes, fromStreaming := bytesBufferDecoderPool.Get(), streamingDecoderPool.Get()
			var wantBytes, wantStreaming any
			if reader >= 2 {
				wantBytes = d
			} else {
				wantStreaming = d
			}
			if fromBytes != wantBytes || fromStreaming != wantStreaming || d.s.rd != nil || d.s.baseOffset != 29 {
				t.Fatalf("reader %d capacity %d: wrong pool or metadata", reader, capacity)
			}
			b := d.s.buf
			if reader >= 2 || capacity > 65536 {
				if b != nil {
					t.Fatalf("reader %d capacity %d: buffer retained", reader, capacity)
				}
			} else if (b == nil) != (buf == nil) || cap(b) != cap(buf) || !bytes.Equal(b, buf) ||
				(len(b) > 0 && &b[0] != &buf[0]) {
				t.Fatalf("reader %d capacity %d: buffer changed", reader, capacity)
			}
		}
	}
}
