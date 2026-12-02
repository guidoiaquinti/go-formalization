package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/fips140"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type block struct{ calls int }

func (b *block) BlockSize() int        { b.calls++; return 16 }
func (*block) Encrypt(dst, src []byte) { copy(dst, src) }
func (*block) Decrypt(dst, src []byte) { copy(dst, src) }

type customBlock struct {
	block
	hookCalls int
	stream    *customStream
	iv        []byte
}
type customStream struct{ marker byte }

func (*customStream) XORKeyStream([]byte, []byte) { panic("unexpected custom stream call") }

func (b *customBlock) NewCTR(iv []byte) cipher.Stream {
	b.hookCalls++
	b.iv = iv
	return b.stream
}

func invoke(b cipher.Block, iv []byte) (stream cipher.Stream, raised any) {
	defer func() { raised = recover() }()
	return cipher.NewCTR(b, iv), nil
}

func profile(kind, length int, fips bool) string {
	generic := &block{}
	custom := &customBlock{stream: &customStream{}}
	var selected cipher.Block = generic
	switch kind {
	case 1:
		selected = custom
	case 2:
		var err error
		selected, err = aes.NewCipher(make([]byte, 16))
		if err != nil {
			log.Fatal(err)
		}
	}
	iv := make([]byte, length)
	stream, raised := invoke(selected, iv)
	calls, hooks := 0, 0
	var status string
	var wantPanic any
	switch {
	case kind == 2 && length != 16:
		status, wantPanic = "aes-invalid", "bad IV length"
	case kind == 2:
		status = "aes"
	case fips:
		status, wantPanic = "prohibited", "crypto/cipher: use of CTR with non-AES ciphers is not allowed in FIPS 140-only mode"
	case kind == 1:
		status, hooks = "custom", 1
		if stream != custom.stream || !bytes.Equal(custom.iv, iv) ||
			(length != 0 && &custom.iv[0] != &iv[0]) {
			log.Fatal("custom hook did not receive the original IV or return its stream")
		}
	case length != 16:
		status, wantPanic, calls = "invalid", "cipher.NewCTR: IV length must equal block size", 1
	default:
		status, calls = "generic", 2
	}
	if raised != wantPanic || (stream == nil) != (wantPanic != nil) ||
		generic.calls != calls || custom.calls != 0 || custom.hookCalls != hooks {
		log.Fatalf("kind %d, length %d: stream %v or panic %v, generic calls %d, custom calls %d/%d",
			kind, length, stream, raised, generic.calls, custom.calls, custom.hookCalls)
	}
	switch status {
	case "aes":
		var got, zero [16]byte
		stream.XORKeyStream(got[:], zero[:])
		if fmt.Sprintf("%x", got) != "66e94bd4ef8a2c3b884cfa59ca342b2e" {
			log.Fatalf("wrong AES CTR first block: %x", got)
		}
	case "generic":
		if fmt.Sprintf("%T", stream) != "*cipher.ctr" {
			log.Fatalf("unexpected generic stream type %T", stream)
		}
		iv[0] = 0xff
		var got, zero [16]byte
		stream.XORKeyStream(got[:], zero[:])
		if got != zero {
			log.Fatalf("CTR retained caller IV storage: %x", got)
		}
	}
	return status
}

func main() {
	lengths := []int{0, 15, 16, 17}
	if len(os.Args) > 1 {
		fips := os.Args[1] == "only"
		if fips140.Enforced() != fips {
			log.Fatal("unexpected FIPS mode")
		}
		for kind := range 3 {
			for _, length := range lengths {
				fmt.Println(profile(kind, length, fips))
			}
		}
		return
	}
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	var wire bytes.Buffer
	var expected []string
	for fips, mode := range []string{"off", "only"} {
		child := exec.Command(exe, mode)
		child.Env = append(os.Environ(), "GODEBUG=fips140="+mode)
		out, err := child.CombinedOutput()
		if err != nil {
			log.Fatalf("FIPS %s: %v\n%s", mode, err, out)
		}
		expected = append(expected, strings.Fields(string(out))...)
		for kind := range 3 {
			for _, length := range lengths {
				fmt.Fprintln(&wire, length, 16, kind, fips)
			}
		}
	}
	const count = 24
	if len(expected) != count {
		log.Fatalf("Go returned %d results, want %d", len(expected), count)
	}
	for i, got := range check.LeanRows("godiff-cipher-new-ctr", count, &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean CTR constructor profiles matched\n", count)
}
