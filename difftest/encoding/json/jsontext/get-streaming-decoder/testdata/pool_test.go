package jsontext

import (
	"bytes"
	"encoding/json/internal/jsonflags"
	"io"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"testing"
)

func TestGoLeanGetStreamingDecoder(t *testing.T) {
	t.Run("helper", func(t *testing.T) {
		checkGetStreamingDecoder(t, getStreamingDecoder)
	})
	t.Run("export", func(t *testing.T) {
		checkGetStreamingDecoder(t, (export{}).GetStreamingDecoder)
	})
}

func checkGetStreamingDecoder(t *testing.T, get func(io.Reader, ...Options) *Decoder) {
	t.Helper()
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	oldBytes, oldStreaming := bytesBufferDecoderPool, streamingDecoderPool
	t.Cleanup(func() { bytesBufferDecoderPool, streamingDecoderPool = oldBytes, oldStreaming })
	changes := [][]Options{
		nil,
		{AllowDuplicateNames(true), AllowInvalidUTF8(true)},
		{AllowDuplicateNames(true), AllowDuplicateNames(false), AllowInvalidUTF8(true), AllowInvalidUTF8(false)},
	}
	var typedNil *bytes.Buffer
	for reader, rd := range []io.Reader{nil, strings.NewReader("x"), bytes.NewBufferString("x"), typedNil} {
		for hit := range 2 {
			for _, capacity := range []int{-1, 0, 32} {
				for profile, opts := range changes {
					var prior []byte
					if capacity >= 0 {
						prior = make([]byte, min(1, capacity), capacity)
					}
					makeDecoder := func() *Decoder {
						d := NewDecoder(strings.NewReader("[1]"), AllowDuplicateNames(true), AllowInvalidUTF8(true))
						if _, err := d.ReadToken(); err != nil {
							t.Fatal(err)
						}
						d.s.buf = prior
						return d
					}
					seeded := [2]*Decoder{makeDecoder(), makeDecoder()}
					var fresh [2]*Decoder
					bytesBufferDecoderPool = &sync.Pool{New: func() any {
						fresh[0] = new(Decoder)
						return fresh[0]
					}}
					streamingDecoderPool = &sync.Pool{New: func() any {
						fresh[1] = new(Decoder)
						return fresh[1]
					}}
					if hit == 1 {
						bytesBufferDecoderPool.Put(seeded[0])
						streamingDecoderPool.Put(seeded[1])
					}
					pool := 1
					wantBuffer := prior[:0]
					if reader >= 2 {
						pool, wantBuffer = 0, nil
					}
					if hit == 0 {
						wantBuffer = nil
					}
					d := get(rd, opts...)
					want := fresh[pool]
					if hit == 1 {
						want = seeded[pool]
					}
					if d == nil || d != want || fresh[1-pool] != nil || (hit == 1 && fresh[pool] != nil) {
						t.Fatalf("reader %d hit %d: incorrect pool or decoder identity", reader, hit)
					}
					b := d.s.buf
					if d.s.rd != rd || len(b) != 0 || cap(b) != cap(wantBuffer) || (b == nil) != (wantBuffer == nil) ||
						(cap(b) > 0 && &b[:cap(b)][0] != &wantBuffer[:cap(wantBuffer)][0]) ||
						d.InputOffset() != 0 || d.s.Tokens.Depth() != 1 || d.s.Tokens.Last.Length() != 0 ||
						d.s.peekPos != 0 || d.s.peekErr != nil ||
						d.s.Flags.Get(jsonflags.AllowDuplicateNames) != (profile == 1) ||
						d.s.Flags.Get(jsonflags.AllowInvalidUTF8) != (profile == 1) {
						t.Fatalf("reader %d hit %d cap %d profile %d: incorrect reset", reader, hit, capacity, profile)
					}
				}
			}
		}
	}
}
