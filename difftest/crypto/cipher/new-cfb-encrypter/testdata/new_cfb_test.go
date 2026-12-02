package cipher

import (
	"bytes"
	"testing"
)

type newCFBBlock struct {
	size, calls int
}

func (b *newCFBBlock) BlockSize() int {
	b.calls++
	if b.size == -1 {
		panic(b)
	}
	return b.size
}
func (*newCFBBlock) Encrypt([]byte, []byte) { panic("unexpected encryption") }
func (*newCFBBlock) Decrypt([]byte, []byte) { panic("unexpected decryption") }

func invokeNewCFB(b Block, iv []byte, decrypt bool) (stream Stream, raised any) {
	defer func() { raised = recover() }()
	return newCFB(b, iv, decrypt), nil
}

func TestGoLeanNewCFB(t *testing.T) {
	for _, decrypt := range []bool{false, true} {
		for _, size := range []int{-2, -1, 0, 1, 2} {
			for _, initial := range [][]byte{nil, {}, {7}, {7, 9}, {7, 9, 11}} {
				b := &newCFBBlock{size: size}
				iv := bytes.Clone(initial)
				stream, raised := invokeNewCFB(b, iv, decrypt)
				var expectedPanic any
				switch {
				case size == -1:
					expectedPanic = b
				case size != len(iv):
					expectedPanic = "cipher.newCFB: IV length must equal block size"
				}
				if b.calls != 1 || raised != expectedPanic || (stream == nil) != (expectedPanic != nil) ||
					!bytes.Equal(iv, initial) {
					t.Fatalf("decrypt %t, size %d, IV %x: wrong result %v, panic %v, calls %d", decrypt, size, iv, stream, raised, b.calls)
				}
				if stream == nil {
					continue
				}
				state, ok := stream.(*cfb)
				if !ok || state.b != b || state.decrypt != decrypt || state.outUsed != size ||
					state.out == nil || state.next == nil || !bytes.Equal(state.out, make([]byte, size)) ||
					!bytes.Equal(state.next, iv) {
					t.Fatalf("wrong CFB state %+v", stream)
				}
				if size > 0 && (&state.next[0] == &iv[0] || &state.next[0] == &state.out[0]) {
					t.Fatal("IV and output storage must be independent")
				}
			}
		}
	}
}
