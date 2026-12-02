package cipher

import (
	"bytes"
	"runtime"
	"testing"
)

type newCBCBlock struct {
	sizes [3]int
	calls int
	iv    []byte
}

func (b *newCBCBlock) BlockSize() int {
	size := b.sizes[b.calls]
	b.calls++
	if len(b.iv) != 0 {
		b.iv[0] += 10
	}
	if size == -2 {
		panic(b)
	}
	return size
}

func (*newCBCBlock) Encrypt([]byte, []byte) { panic("unexpected encryption") }
func (*newCBCBlock) Decrypt([]byte, []byte) { panic("unexpected decryption") }

func invokeNewCBC(b Block, iv []byte) (result *cbc, raised any) {
	defer func() { raised = recover() }()
	return newCBC(b, iv), nil
}

func TestGoLeanNewCBC(t *testing.T) {
	sizes := []int{-2, -1, 0, 1, 16}
	for _, initial := range [][]byte{nil, {}, {11, 22}} {
		for _, first := range sizes {
			for _, second := range sizes {
				iv := bytes.Clone(initial)
				b := &newCBCBlock{sizes: [3]int{first, second}, iv: iv}
				result, raised := invokeNewCBC(b, iv)
				switch {
				case first == -2 || second == -2:
					calls := 2
					if first == -2 {
						calls = 1
					}
					if result != nil || raised != b || b.calls != calls {
						t.Fatalf("sizes %v: panic %v after %d calls", b.sizes, raised, b.calls)
					}
				case second < 0:
					if _, ok := raised.(runtime.Error); !ok || result != nil || b.calls != 2 {
						t.Fatalf("sizes %v: expected allocation panic after two calls", b.sizes)
					}
				default:
					want := bytes.Clone(initial)
					if len(want) != 0 {
						want[0] += 10
					}
					if raised != nil || b.calls != 2 || result == nil || result.b != b ||
						result.blockSize != first || !bytes.Equal(result.iv, want) ||
						(result.iv == nil) != (initial == nil) || result.tmp == nil ||
						!bytes.Equal(result.tmp, make([]byte, second)) {
						t.Fatalf("sizes %v: unexpected state %+v or panic %v", b.sizes, result, raised)
					}
					if len(iv) != 0 && (&result.iv[0] == &iv[0] || iv[0] != 31) {
						t.Fatal("IV was not cloned between the BlockSize calls")
					}
				}
			}
		}
	}
}

func invokeNewCBCGeneric(constructor func(Block, []byte) BlockMode, b Block, iv []byte) (result BlockMode, raised any) {
	defer func() { raised = recover() }()
	return constructor(b, iv), nil
}

func TestGoLeanNewCBCGenericModes(t *testing.T) {
	t.Run("encrypter", func(t *testing.T) {
		checkGenericMode(t, newCBCGenericEncrypter, "cipher.NewCBCEncrypter: IV length must equal block size",
			func(mode BlockMode) *cbc {
				state, _ := mode.(*cbcEncrypter)
				return (*cbc)(state)
			})
	})
	t.Run("decrypter", func(t *testing.T) {
		checkGenericMode(t, newCBCGenericDecrypter, "cipher.NewCBCDecrypter: IV length must equal block size",
			func(mode BlockMode) *cbc {
				state, _ := mode.(*cbcDecrypter)
				return (*cbc)(state)
			})
	})
}

func checkGenericMode(t *testing.T, constructor func(Block, []byte) BlockMode, mismatch string, unwrap func(BlockMode) *cbc) {
	t.Helper()
	sizes := []int{-2, -1, 0, 1, 16}
	for _, initial := range [][]byte{nil, {}, {11, 22}} {
		for _, validate := range []int{-2, -1, 0, 2} {
			for _, cached := range sizes {
				for _, scratch := range sizes {
					iv := bytes.Clone(initial)
					block := &newCBCBlock{sizes: [3]int{validate, cached, scratch}, iv: iv}
					mode, raised := invokeNewCBCGeneric(constructor, block, iv)
					var wantPanic any
					calls := 3
					switch {
					case validate == -2:
						wantPanic, calls = block, 1
					case validate != len(iv):
						wantPanic, calls = mismatch, 1
					case cached == -2:
						wantPanic, calls = block, 2
					case scratch == -2:
						wantPanic = block
					case scratch < 0:
						var ok bool
						wantPanic, ok = raised.(runtime.Error)
						if !ok {
							t.Fatalf("sizes %v: expected allocation panic", block.sizes)
						}
					}
					if block.calls != calls || raised != wantPanic || (mode == nil) != (wantPanic != nil) {
						t.Fatalf("sizes %v: mode %v, panic %v, calls %d", block.sizes, mode, raised, block.calls)
					}
					if len(iv) != 0 && iv[0] != byte(11+10*calls) {
						t.Fatalf("sizes %v: callback mutation missing from IV %x", block.sizes, iv)
					}
					if mode == nil {
						continue
					}
					state := unwrap(mode)
					wantIV := bytes.Clone(initial)
					if len(wantIV) != 0 {
						wantIV[0] = 31
					}
					if state == nil || state.b != block || state.blockSize != cached ||
						!bytes.Equal(state.iv, wantIV) || (state.iv == nil) != (initial == nil) ||
						state.tmp == nil || !bytes.Equal(state.tmp, make([]byte, scratch)) {
						t.Fatalf("sizes %v: wrong generic mode %+v", block.sizes, mode)
					}
				}
			}
		}
	}
}
