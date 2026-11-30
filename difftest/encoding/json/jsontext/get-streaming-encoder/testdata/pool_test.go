package jsontext

import (
	"bytes"
	"encoding/json/internal/jsonflags"
	"io"
	"runtime"
	"runtime/debug"
	"sync"
	"testing"
)

func TestGoLeanGetStreamingEncoder(t *testing.T) {
	t.Run("helper", func(t *testing.T) {
		checkGetStreamingEncoder(t, getStreamingEncoder)
	})
	t.Run("export", func(t *testing.T) {
		checkGetStreamingEncoder(t, (export{}).GetStreamingEncoder)
	})
}

func checkGetStreamingEncoder(t *testing.T, get func(io.Writer, ...Options) *Encoder) {
	t.Helper()
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	oldBytes, oldStreaming := bytesBufferEncoderPool, streamingEncoderPool
	t.Cleanup(func() { bytesBufferEncoderPool, streamingEncoderPool = oldBytes, oldStreaming })
	options := [][]Options{nil, {Multiline(true)}, {Multiline(true), SpaceAfterColon(false)}}
	backing := append(make([]byte, 0, 32), "old"...)
	bb := bytes.NewBuffer(backing)
	var typedNil *bytes.Buffer
	for writer, wr := range []io.Writer{nil, io.Discard, bb, typedNil} {
		for hit := range 2 {
			for _, capacity := range []int{-1, 0, 32} {
				for mode, opts := range options {
					var prior []byte
					if capacity >= 0 {
						prior = make([]byte, min(1, capacity), capacity)
					}
					newSeed := func() *Encoder {
						e := NewEncoder(io.Discard, SpaceAfterComma(true))
						if err := e.WriteToken(BeginArray); err != nil {
							t.Fatal(err)
						}
						e.s.Buf = prior
						return e
					}
					seeds := [2]*Encoder{newSeed(), newSeed()}
					var fresh [2]*Encoder
					bytesBufferEncoderPool = &sync.Pool{New: func() any { fresh[0] = new(Encoder); return fresh[0] }}
					streamingEncoderPool = &sync.Pool{New: func() any { fresh[1] = new(Encoder); return fresh[1] }}
					if hit == 1 {
						bytesBufferEncoderPool.Put(seeds[0])
						streamingEncoderPool.Put(seeds[1])
					}
					pool := 1
					var storage []byte
					if hit == 1 {
						storage = prior[:0]
					}
					if writer >= 2 {
						pool, storage = 0, nil
					}
					if writer == 2 {
						storage = bb.AvailableBuffer()
					}
					e := get(wr, opts...)
					want := fresh[pool]
					if hit == 1 {
						want = seeds[pool]
					}
					if e == nil || e != want || fresh[1-pool] != nil || (hit == 1 && fresh[pool] != nil) {
						t.Fatalf("writer %d hit %d: wrong pool or encoder", writer, hit)
					}
					b := e.s.Buf
					if e.s.wr != wr || bb.String() != "old" || len(b) != 0 ||
						(b == nil) != (storage == nil) || cap(b) != cap(storage) ||
						(cap(b) > 0 && &b[:1][0] != &storage[:1][0]) ||
						e.OutputOffset() != 0 || e.s.Tokens.Depth() != 1 || e.s.Tokens.Last.Length() != 0 ||
						e.s.Flags.Get(jsonflags.Multiline) != (mode != 0) ||
						e.s.Flags.Get(jsonflags.SpaceAfterColon) != (mode == 1) ||
						e.s.Flags.Get(jsonflags.SpaceAfterComma) {
						t.Fatalf("writer %d hit %d capacity %d mode %d: incorrect reset", writer, hit, capacity, mode)
					}
				}
			}
		}
	}
}
