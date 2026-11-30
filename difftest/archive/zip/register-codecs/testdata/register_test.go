package zip

import (
	"io"
	"reflect"
	"sync"
	"testing"
)

type taggedCodecCloser struct{ tag int }

func (*taggedCodecCloser) Read([]byte) (int, error)    { return 0, io.EOF }
func (*taggedCodecCloser) Write(p []byte) (int, error) { return len(p), nil }
func (*taggedCodecCloser) Close() error                { return nil }

func TestGoLeanRegisterCodecs(t *testing.T) {
	t.Run("compressor", func(t *testing.T) {
		checkCodecRegistration(t, &compressors, RegisterCompressor, "compressor already registered",
			func(tag int) Compressor {
				return func(io.Writer) (io.WriteCloser, error) { return &taggedCodecCloser{tag}, nil }
			},
			func(c Compressor) int {
				result, err := c(io.Discard)
				if err != nil {
					t.Fatal(err)
				}
				return result.(*taggedCodecCloser).tag
			})
	})
	t.Run("decompressor", func(t *testing.T) {
		checkCodecRegistration(t, &decompressors, RegisterDecompressor, "decompressor already registered",
			func(tag int) Decompressor {
				return func(io.Reader) io.ReadCloser { return &taggedCodecCloser{tag} }
			},
			func(c Decompressor) int { return c(nil).(*taggedCodecCloser).tag })
	})
}

func checkCodecRegistration[C any](t *testing.T, table *sync.Map, register func(uint16, C),
	duplicate string, tagged func(int) C, tagOf func(C) int) {
	t.Helper()
	var typedNil C
	builtin := func(key uint16) uintptr {
		v, present := table.Load(key)
		callback, ok := v.(C)
		if !present || !ok || reflect.ValueOf(callback).IsNil() {
			t.Fatalf("missing built-in callback for method %d", key)
		}
		return reflect.ValueOf(callback).Pointer()
	}
	store := builtin(Store)
	deflate := builtin(Deflate)
	try := func(method uint16, callback C) (fault any) {
		defer func() { fault = recover() }()
		register(method, callback)
		return nil
	}
	count := 0
	for id := range 1 << 16 {
		method := uint16(id)
		isBuiltin := method == Store || method == Deflate
		profiles := []int{0, 1, 2}
		if isBuiltin {
			profiles = []int{3}
		}
		for _, prior := range profiles {
			for replacement := range 2 {
				if !isBuiltin {
					table.Delete(method)
					if prior == 1 {
						table.Store(method, typedNil)
					} else if prior == 2 {
						table.Store(method, tagged(11))
					}
				}
				callback := typedNil
				if replacement == 1 {
					callback = tagged(22)
				}
				fault := try(method, callback)
				var wantFault any
				if prior != 0 {
					wantFault = duplicate
				}
				if fault != wantFault {
					t.Fatalf("method %d profile %d: panic %v, want %v", method, prior, fault, wantFault)
				}
				if builtin(Store) != store || builtin(Deflate) != deflate {
					t.Fatalf("method %d profile %d changed a built-in callback", method, prior)
				}
				if !isBuiltin {
					raw, present := table.Load(method)
					stored, ok := raw.(C)
					if !present || !ok {
						t.Fatalf("method %d profile %d stored %T", method, prior, raw)
					}
					wantNil := prior == 1 || prior == 0 && replacement == 0
					if reflect.ValueOf(stored).IsNil() != wantNil {
						t.Fatalf("method %d profile %d: typed nil mismatch", method, prior)
					}
					if !wantNil {
						wantTag := 22
						if prior == 2 {
							wantTag = 11
						}
						if got := tagOf(stored); got != wantTag {
							t.Fatalf("method %d profile %d: tag %d, want %d", method, prior, got, wantTag)
						}
					}
				}
				count++
			}
		}
		if !isBuiltin {
			table.Delete(method)
		}
	}
	t.Logf("%d pinned registration transitions", count)
}
