package jsontext

import (
	"runtime"
	"runtime/debug"
	"sync"
	"testing"
)

func TestGoLeanPutBufferedEncoder(t *testing.T) {
	t.Run("helper", func(t *testing.T) {
		checkPutBufferedEncoder(t, putBufferedEncoder)
	})
	t.Run("export", func(t *testing.T) {
		checkPutBufferedEncoder(t, (export{}).PutBufferedEncoder)
	})
}

func checkPutBufferedEncoder(t *testing.T, put func(*Encoder)) {
	t.Helper()
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	original := bufferedEncoderPool
	t.Cleanup(func() { bufferedEncoderPool = original })
	bufferedEncoderPool = new(sync.Pool)
	for _, capacity := range []int{-1, 0, 4095, 4096, 4097, 4100, 65536} {
		for _, length := range []int{0, max(0, capacity/4-1), capacity / 4, max(0, capacity)} {
			for _, scratch := range []int{-1, 0, 65535, 65536, 65537} {
				for strikes := range 5 {
					e := new(Encoder)
					if capacity >= 0 {
						e.s.Buf = make([]byte, length, capacity)
					}
					if scratch >= 0 {
						e.s.availBuffer = make([]byte, 0, scratch)
					}
					output, auxiliary := e.s.Buf, e.s.availBuffer
					e.s.bufStats = bufferStatistics{strikes: strikes, prevLen: 17}
					want := bufferStatistics{prevLen: 17}
					if scratch > 65536 {
						auxiliary = nil
					}
					if capacity > 4096 && length < capacity/4 {
						if strikes == 4 {
							output, want.prevLen = nil, length
						} else {
							want.strikes = strikes + 1
						}
					}
					put(e)
					if bufferedEncoderPool.Get() != e || e.s.bufStats != want ||
						!sameBufferHeader(e.s.Buf, output) || !sameBufferHeader(e.s.availBuffer, auxiliary) {
						t.Fatalf("capacity %d length %d scratch %d strikes %d: incorrect return", capacity, length, scratch, strikes)
					}
				}
			}
		}
	}
}

func sameBufferHeader(a, b []byte) bool {
	return (a == nil) == (b == nil) && len(a) == len(b) && cap(a) == cap(b) &&
		(cap(a) == 0 || &a[:cap(a)][0] == &b[:cap(b)][0])
}
