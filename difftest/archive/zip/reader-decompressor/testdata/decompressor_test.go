package zip

import (
	"io"
	"reflect"
	"testing"
)

type taggedDecompressorReader struct {
	io.Reader
	tag int
}

func (*taggedDecompressorReader) Close() error { return nil }

func taggedDecompressor(tag int) Decompressor {
	return func(r io.Reader) io.ReadCloser { return &taggedDecompressorReader{r, tag} }
}

func TestGoLeanReaderDecompressor(t *testing.T) {
	const custom = 65535
	const nilMethod = 65534
	RegisterDecompressor(custom, taggedDecompressor(3))
	RegisterDecompressor(nilMethod, nil)
	t.Cleanup(func() {
		decompressors.Delete(uint16(custom))
		decompressors.Delete(uint16(nilMethod))
	})
	store := reflect.ValueOf(io.NopCloser).Pointer()
	deflate := reflect.ValueOf(newFlateReader).Pointer()
	for profile := range 5 {
		for i := range 1 << 16 {
			method := uint16(i)
			var reader Reader
			switch profile {
			case 1:
				reader.RegisterDecompressor(method, nil)
			case 2:
				reader.RegisterDecompressor(method, taggedDecompressor(4))
			case 3:
				reader.RegisterDecompressor(method+1, taggedDecompressor(5))
			}
			want := 0
			switch method {
			case Store:
				want = 1
			case Deflate:
				want = 2
			case custom:
				want = 3
			}
			if profile == 2 {
				want = 4
			}
			var callback Decompressor
			if profile == 4 {
				callback = decompressor(method)
			} else {
				callback = reader.decompressor(method)
			}
			got := 0
			if callback != nil {
				switch reflect.ValueOf(callback).Pointer() {
				case store:
					got = 1
				case deflate:
					got = 2
				default:
					result, ok := callback(nil).(*taggedDecompressorReader)
					if !ok {
						t.Fatalf("profile %d method %d: unexpected callback", profile, method)
					}
					got = result.tag
				}
			}
			if got != want {
				t.Fatalf("profile %d method %d: got callback %d, want %d", profile, method, got, want)
			}
		}
	}
	t.Log("262144 receiver lookups and 65536 direct package lookups agree with pinned Go")
}
