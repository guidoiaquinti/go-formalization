package main

import (
	"bytes"
	"crypto/cipher"
	"crypto/fips140"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var sizes = []int{-2, -1, 0, 1, 2}
var ivs = [][]byte{nil, {}, {7}, {7, 9}, {7, 9, 11}}

type block struct {
	size, sizeCalls, encryptCalls int
}

func (b *block) BlockSize() int {
	b.sizeCalls++
	if b.size == -1 {
		panic(b)
	}
	return b.size
}
func (b *block) Encrypt(dst, src []byte) {
	b.encryptCalls++
	copy(dst, src)
}
func (*block) Decrypt([]byte, []byte) { panic("unexpected decryption call") }

func invoke(direction int, b cipher.Block, iv []byte) (stream cipher.Stream, raised any) {
	defer func() { raised = recover() }()
	if direction == 1 {
		return cipher.NewCFBDecrypter(b, iv), nil
	}
	return cipher.NewCFBEncrypter(b, iv), nil
}

func runProfile(direction, size int, initial []byte, fips bool) string {
	b := &block{size: size}
	iv := bytes.Clone(initial)
	stream, raised := invoke(direction, b, iv)
	expectedCalls := 1
	var expectedPanic any
	var status string
	switch {
	case fips:
		expectedCalls = 0
		expectedPanic, status = "crypto/cipher: use of CFB is not allowed in FIPS 140-only mode", "prohibited"
	case size == -1:
		expectedPanic, status = b, "callback"
	case size != len(iv):
		expectedPanic, status = "cipher.newCFB: IV length must equal block size", "invalid"
	default:
		status = "encrypt"
		if direction == 1 {
			status = "decrypt"
		}
	}
	if raised != expectedPanic || (stream == nil) != (expectedPanic != nil) ||
		b.sizeCalls != expectedCalls || b.encryptCalls != 0 || !bytes.Equal(iv, initial) {
		log.Fatalf("size %d, IV %x: wrong construction, stream %v, panic %v, calls %d", size, initial, stream, raised, b.sizeCalls)
	}
	if stream != nil && size != 0 {
		for i := range iv {
			iv[i] = 0
		}
		input := []byte{3, 5, 6, 8}[:2*size]
		want := make([]byte, len(input))
		for i := range size {
			want[i] = input[i] ^ initial[i]
			feedback := want[i]
			if direction == 1 {
				feedback = input[i]
			}
			want[size+i] = input[size+i] ^ feedback
		}
		got := make([]byte, len(input))
		stream.XORKeyStream(got, input)
		if !bytes.Equal(got, want) || b.encryptCalls != 2 || b.sizeCalls != 1 {
			log.Fatalf("size %d: stream output %x, want %x", size, got, want)
		}
	}
	return fmt.Sprintf("%s|%d", status, b.sizeCalls)
}

func main() {
	if len(os.Args) > 1 {
		fips := os.Args[1] == "only"
		if fips140.Enforced() != fips {
			log.Fatal("unexpected FIPS mode")
		}
		for direction := range 2 {
			for _, size := range sizes {
				for _, iv := range ivs {
					fmt.Println(runProfile(direction, size, iv, fips))
				}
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
		writeProfiles(&wire, 0, fips)
	}
	if err := check.TestInPackage("crypto/cipher", "TestGoLeanNewCFB", "difftest/crypto/cipher/new-cfb-encrypter/testdata/new_cfb_test.go"); err != nil {
		log.Fatal(err)
	}
	publicCount := 4 * len(sizes) * len(ivs)
	if len(expected) != publicCount {
		log.Fatalf("Go returned %d public results, want %d", len(expected), publicCount)
	}
	expected = append(expected, expected[:publicCount/2]...)
	writeProfiles(&wire, 2, 0)
	count := len(expected)

	for i, got := range check.LeanRows("godiff-cipher-new-cfb-encrypter", count, &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean CFB constructor profiles matched\n", count)
}

func writeProfiles(wire *bytes.Buffer, directionBase, fips int) {
	for direction := directionBase; direction < directionBase+2; direction++ {
		for _, size := range sizes {
			for _, iv := range ivs {
				fmt.Fprint(wire, direction, " ", fips, " ", size)
				for _, b := range iv {
					fmt.Fprint(wire, " ", b)
				}
				fmt.Fprintln(wire)
			}
		}
	}
}
