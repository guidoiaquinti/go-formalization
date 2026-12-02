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
	"reflect"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type otherBlock struct{ cipher.Block }

func (otherBlock) BlockSize() int { panic("unexpected block size query") }

func invoke(block cipher.Block) (aead cipher.AEAD, err error, raised any) {
	defer func() { raised = recover() }()
	aead, err = cipher.NewGCMWithRandomNonce(block)
	return
}

func aesBlock(size int) cipher.Block {
	b, err := aes.NewCipher(make([]byte, size))
	if err != nil {
		log.Fatal(err)
	}
	return b
}

func runProfiles() {
	aes128 := aesBlock(16)
	nilAES := reflect.Zero(reflect.TypeOf(aes128)).Interface().(cipher.Block)
	for i, b := range []cipher.Block{nil, otherBlock{aes128}, nilAES, aes128, aesBlock(24), aesBlock(32)} {
		aead, err, raised := invoke(b)
		switch {
		case i < 2:
			if aead != nil || raised != nil || err == nil || err.Error() != "cipher: NewGCMWithRandomNonce requires aes.Block" {
				log.Fatalf("profile %d: unexpected rejection %v, %v, %v", i, aead, err, raised)
			}
			fmt.Println("rejected")
		case i == 2:
			if _, ok := raised.(runtime.Error); !ok || aead != nil || err != nil {
				log.Fatalf("typed nil AES: expected runtime panic, got %v, %v, %v", aead, err, raised)
			}
			fmt.Println("panic")
		default:
			if fmt.Sprintf("%T", aead) != "cipher.gcmWithRandomNonce" || err != nil || raised != nil ||
				aead.NonceSize() != 0 || aead.Overhead() != 28 {
				log.Fatalf("profile %d: unexpected wrapper %T, %v, %v", i, aead, err, raised)
			}
			fmt.Printf("ok:%d:%d\n", aead.NonceSize(), aead.Overhead())
		}
	}
}

func main() {
	if len(os.Args) > 1 {
		if fips140.Enforced() != (os.Args[1] == "only") {
			log.Fatal("unexpected FIPS mode")
		}
		runProfiles()
		return
	}
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	var wire bytes.Buffer
	var expected []string
	for _, mode := range []string{"off", "only"} {
		child := exec.Command(exe, mode)
		child.Env = append(os.Environ(), "GODEBUG=fips140="+mode)
		out, err := child.CombinedOutput()
		if err != nil {
			log.Fatalf("FIPS %s: %v\n%s", mode, err, out)
		}
		rows := strings.Fields(string(out))
		if len(rows) != 6 {
			log.Fatalf("FIPS %s: expected six profiles, got %q", mode, out)
		}
		expected = append(expected, rows...)
		for kind := range rows {
			fmt.Fprintln(&wire, kind)
		}
	}
	for i, got := range check.LeanRows("godiff-cipher-new-gcm-with-random-nonce", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean random-nonce GCM constructor profiles matched\n", len(expected))
}
