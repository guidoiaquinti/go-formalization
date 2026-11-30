package jsontext

import (
	"encoding/json/internal/jsonflags"
	"io"
	"runtime"
	"runtime/debug"
	"sync"
	"testing"
)

func TestGoLeanGetBufferedEncoder(t *testing.T) {
	t.Run("helper", func(t *testing.T) {
		checkGetBufferedEncoder(t, getBufferedEncoder)
	})
	t.Run("export", func(t *testing.T) {
		checkGetBufferedEncoder(t, (export{}).GetBufferedEncoder)
	})
}

func checkGetBufferedEncoder(t *testing.T, get func(...Options) *Encoder) {
	t.Helper()
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	old := bufferedEncoderPool
	t.Cleanup(func() { bufferedEncoderPool = old })
	var allocated *Encoder
	bufferedEncoderPool = &sync.Pool{New: func() any {
		allocated = new(Encoder)
		return allocated
	}}
	fresh := get()
	if fresh != allocated || fresh.s.Buf == nil || len(fresh.s.Buf) != 0 || cap(fresh.s.Buf) != 64 {
		t.Fatal("pool miss returned wrong encoder or buffer")
	}

	options := [][]Options{nil, {Multiline(true)}, {Multiline(true), SpaceAfterColon(false)}}
	for _, capacity := range []int{-1, 0, 1, 81} {
		for _, previous := range []int{0, 1, 62, 63, 64, 65, 127, 128, 4095, 4096, 65535, 65536} {
			for mode, opts := range options {
				e := NewEncoder(io.Discard, SpaceAfterComma(true))
				if err := e.WriteToken(BeginArray); err != nil {
					t.Fatal(err)
				}
				var buf []byte
				n := capacity
				if capacity >= 0 {
					buf = make([]byte, min(1, capacity), capacity)
				} else {
					n = 64
					for n <= previous {
						n *= 2
					}
				}
				e.s.Buf = buf
				e.s.bufStats = bufferStatistics{strikes: 2, prevLen: previous}
				e.s.availBuffer = make([]byte, 0, 7)
				scratch := &e.s.availBuffer[:7][0]
				bufferedEncoderPool.Put(e)
				got := get(opts...)
				if got != e || got.s.wr != nil || got.OutputOffset() != 0 ||
					got.s.Tokens.Depth() != 1 || got.s.Tokens.Last.Length() != 0 ||
					got.s.Buf == nil || len(got.s.Buf) != 0 || cap(got.s.Buf) != n ||
					(capacity > 0 && &got.s.Buf[:n][0] != &buf[0]) ||
					got.s.bufStats != (bufferStatistics{strikes: 2, prevLen: previous}) ||
					cap(got.s.availBuffer) != 7 || scratch != &got.s.availBuffer[:7][0] ||
					got.s.Flags.Get(jsonflags.Multiline) != (mode != 0) ||
					got.s.Flags.Get(jsonflags.SpaceAfterColon) != (mode == 1) ||
					got.s.Flags.Get(jsonflags.SpaceAfterComma) {
					t.Fatalf("capacity %d previous %d mode %d: incorrect reset", capacity, previous, mode)
				}
			}
		}
	}
}
