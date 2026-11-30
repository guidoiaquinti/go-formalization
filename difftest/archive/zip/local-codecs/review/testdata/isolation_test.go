package zip

import (
	"io"
	"testing"
)

func TestGoLeanLocalCodecIsolation(t *testing.T) {
	const method uint16 = 65534
	old, wasPresent := compressors.Load(method)
	defer func() {
		if wasPresent {
			compressors.Store(method, old)
		} else {
			compressors.Delete(method)
		}
	}()
	wrap := func(id codecIdentity) Compressor {
		return func(io.Writer) (io.WriteCloser, error) { return id, nil }
	}
	pkg := wrap(4)
	compressors.Store(method, pkg)
	left, right := new(Writer), new(Writer)
	left.RegisterCompressor(method, wrap(1))
	right.RegisterCompressor(method, wrap(2))
	left.RegisterCompressor(method, nil)
	observed := func(fn Compressor) int {
		if fn == nil {
			t.Fatal("missing expected compressor")
		}
		w, err := fn(nil)
		if err != nil {
			t.Fatal(err)
		}
		return int(w.(codecIdentity))
	}
	if a, b, global := observed(left.compressor(method)), observed(right.compressor(method)), observed(compressor(method)); a != 4 || b != 2 || global != 4 {
		t.Fatalf("left/right/package identities %d/%d/%d, want 4/2/4", a, b, global)
	}
	first, second := new(Reader), new(Reader)
	first.RegisterDecompressor(method, func(io.Reader) io.ReadCloser { return codecIdentity(7) })
	second.RegisterDecompressor(method, nil)
	if got := first.decompressors[method](nil); got != codecIdentity(7) {
		t.Fatalf("reader's decompressor changed to %v after another receiver registered nil", got)
	}
	if fn, present := second.decompressors[method]; fn != nil || !present {
		t.Fatal("reader did not retain an explicit nil entry")
	}
}
