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

func TestGoLeanGetBufferedDecoder(t *testing.T) {
	t.Run("helper", func(t *testing.T) {
		checkBufferedDecoder(t, getBufferedDecoder)
	})
	t.Run("export", func(t *testing.T) {
		checkBufferedDecoder(t, (export{}).GetBufferedDecoder)
	})
}

func checkBufferedDecoder(t *testing.T, get func([]byte, ...Options) *Decoder) {
	t.Helper()
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	original := bufferedDecoderPool
	t.Cleanup(func() { bufferedDecoderPool = original })
	var allocated *Decoder
	bufferedDecoderPool = &sync.Pool{New: func() any {
		allocated = new(Decoder)
		return allocated
	}}
	variants := []Options{AllowDuplicateNames(false), AllowDuplicateNames(true), AllowInvalidUTF8(false), AllowInvalidUTF8(true)}
	for hit := range 2 {
		for _, buffer := range [][]byte{nil, make([]byte, 0, 8), []byte("[1]")} {
			for _, changes := range [][]int{nil, {1}, {3}, {1, 0, 3}, {3, 1, 2}} {
				var opts []Options
				dup, utf8 := false, false
				for _, c := range changes {
					opts = append(opts, variants[c])
					if c < 2 {
						dup = c == 1
					} else {
						utf8 = c == 3
					}
				}
				allocated = nil
				var old *Decoder
				if hit == 1 {
					old = NewDecoder(strings.NewReader("[1]"), AllowDuplicateNames(true), AllowInvalidUTF8(true))
					if _, err := old.ReadToken(); err != nil {
						t.Fatal(err)
					}
					bufferedDecoderPool.Put(old)
				}
				d := get(buffer, opts...)
				if (hit == 1 && (d != old || allocated != nil)) ||
					(hit == 0 && d != allocated) || d == nil {
					t.Fatalf("hit %d: incorrect decoder identity", hit)
				}
				b := d.s.buf
				if d.s.rd != nil || (b == nil) != (buffer == nil) || !bytes.Equal(b, buffer) ||
					cap(b) != cap(buffer) || (cap(b) > 0 && &b[:cap(b)][0] != &buffer[:cap(buffer)][0]) ||
					d.InputOffset() != 0 || d.s.Tokens.Depth() != 1 || d.s.Tokens.Last.Length() != 0 ||
					d.s.peekPos != 0 || d.s.peekErr != nil ||
					d.s.Flags.Get(jsonflags.AllowDuplicateNames) != dup || d.s.Flags.Get(jsonflags.AllowInvalidUTF8) != utf8 {
					t.Fatalf("hit %d, buffer %q, options %v: incorrect reset state", hit, buffer, changes)
				}
				if len(buffer) == 0 {
					if _, err := d.ReadToken(); err != io.EOF {
						t.Fatalf("empty input: got %v, want EOF", err)
					}
				}
			}
		}
	}
}
