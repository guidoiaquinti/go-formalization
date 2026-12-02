package cipher

import (
	"bytes"
	"crypto/fips140"
	"os"
	"os/exec"
	"testing"
)

type newOFBBlock struct{ size, calls int }

func (b *newOFBBlock) BlockSize() int {
	b.calls++
	if b.size == -1 {
		panic(b)
	}
	return b.size
}
func (*newOFBBlock) Encrypt([]byte, []byte) { panic("unexpected encryption") }
func (*newOFBBlock) Decrypt([]byte, []byte) { panic("unexpected decryption") }

func invokeNewOFB(b Block, iv []byte) (stream Stream, raised any) {
	defer func() { raised = recover() }()
	return NewOFB(b, iv), nil
}

func TestGoLeanNewOFB(t *testing.T) {
	mode := os.Getenv("GOLEAN_OFB_TEST_MODE")
	if mode == "" {
		for _, setting := range []string{"off", "only"} {
			cmd := exec.Command(os.Args[0], "-test.run=^TestGoLeanNewOFB$")
			cmd.Env = append(os.Environ(), "GOLEAN_OFB_TEST_MODE="+setting, "GODEBUG=fips140="+setting)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("FIPS %s: %v\n%s", setting, err, out)
			}
		}
		return
	}
	enforced := mode == "only"
	if fips140.Enforced() != enforced {
		t.Fatal("unexpected FIPS mode")
	}
	for _, size := range []int{-2, -1, 0, 1, 16, 511, 512, 513} {
		for _, length := range []int{0, 1, 2, 15, 16, 17, 510, 511, 512, 513, 514} {
			b := &newOFBBlock{size: size}
			iv := make([]byte, length)
			for i := range iv {
				iv[i] = byte(i + 1)
			}
			initial := bytes.Clone(iv)
			stream, raised := invokeNewOFB(b, iv)
			var wantPanic any
			calls := 1
			switch {
			case enforced:
				wantPanic, calls = "crypto/cipher: use of OFB is not allowed in FIPS 140-only mode", 0
			case size == -1:
				wantPanic = b
			case size != length:
				wantPanic = "cipher.NewOFB: IV length must equal block size"
			}
			if raised != wantPanic || b.calls != calls || (stream == nil) != (wantPanic != nil) || !bytes.Equal(iv, initial) {
				t.Fatalf("size %d, length %d: wrong stream %v or panic %v, calls %d", size, length, stream, raised, b.calls)
			}
			if stream == nil {
				continue
			}
			state, ok := stream.(*ofb)
			if !ok || state.b != b || state.outUsed != 0 || !bytes.Equal(state.cipher, initial) ||
				state.cipher == nil || len(state.out) != 0 || cap(state.out) != max(512, size) {
				t.Fatalf("size %d: wrong OFB state %+v", size, stream)
			}
			if length != 0 && &state.cipher[0] == &iv[0] {
				t.Fatal("OFB retained the caller's IV storage")
			}
		}
	}
}
