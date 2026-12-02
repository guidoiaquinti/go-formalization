package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/fips140"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var hookError = errors.New("custom GCM constructor error")

type block struct{ size, calls int }

func (b *block) BlockSize() int       { b.calls++; return b.size }
func (*block) Encrypt([]byte, []byte) { panic("unexpected encryption") }
func (*block) Decrypt([]byte, []byte) { panic("unexpected decryption") }

type customBlock struct {
	block
	fail              bool
	calls, nonce, tag int
	result            *customAEAD
}

type customAEAD struct{ nonce, tag int }

func (a *customAEAD) NonceSize() int                                    { return a.nonce }
func (a *customAEAD) Overhead() int                                     { return a.tag }
func (*customAEAD) Seal([]byte, []byte, []byte, []byte) []byte          { panic("unexpected Seal") }
func (*customAEAD) Open([]byte, []byte, []byte, []byte) ([]byte, error) { panic("unexpected Open") }

func (b *customBlock) NewGCM(nonce, tag int) (cipher.AEAD, error) {
	b.calls++
	b.nonce, b.tag = nonce, tag
	if b.fail {
		return nil, hookError
	}
	return b.result, nil
}

var nonceSizes = []int{math.MinInt, -1, 0, 1, 11, 12, 13, math.MaxInt}

var tagSizes = []int{math.MinInt, 11, 12, 13, 14, 15, 16, 17, math.MaxInt}

type variant int

const (
	defaultSizes variant = iota
	explicitNonce
	explicitTag
)

func profile(kind, nonce, tag int, fips bool, constructor variant) string {
	fallback := &block{size: 8}
	custom := &customBlock{block: block{size: 8}, fail: kind == 4, result: &customAEAD{nonce: nonce, tag: tag}}
	var selected cipher.Block = fallback
	switch kind {
	case 0:
		var err error
		selected, err = aes.NewCipher(make([]byte, 16))
		if err != nil {
			log.Fatal(err)
		}
	case 1:
		fallback.size = 16
	case 3, 4:
		selected = custom
	}
	var result cipher.AEAD
	var err error
	switch constructor {
	case explicitNonce:
		result, err = cipher.NewGCMWithNonceSize(selected, nonce)
	case explicitTag:
		result, err = cipher.NewGCMWithTagSize(selected, tag)
	default:
		result, err = cipher.NewGCM(selected)
	}
	if fips {
		const want = "crypto/cipher: use of GCM with arbitrary IVs is not allowed in FIPS 140-only mode, use NewGCMWithRandomNonce"
		if result != nil || err == nil || err.Error() != want || fallback.calls != 0 || custom.calls != 0 || custom.block.calls != 0 {
			log.Fatalf("FIPS gate failed for kind %d: %v / %v", kind, result, err)
		}
		return "prohibited"
	}
	if tag < 12 || tag > 16 {
		if result != nil || err == nil || err.Error() != "cipher: incorrect tag size given to GCM" ||
			fallback.calls != 0 || custom.calls != 0 || custom.block.calls != 0 {
			log.Fatalf("wrong tag rejection for kind %d and tag %d: %v / %v", kind, tag, result, err)
		}
		return "invalid-tag"
	}
	if nonce <= 0 {
		if result != nil || err == nil || err.Error() != "cipher: the nonce can't have zero length" ||
			fallback.calls != 0 || custom.calls != 0 || custom.block.calls != 0 {
			log.Fatalf("wrong nonce rejection for kind %d and nonce %d: %v / %v", kind, nonce, result, err)
		}
		return "invalid-nonce"
	}
	if kind >= 3 && (custom.calls != 1 || custom.block.calls != 0 || custom.nonce != nonce || custom.tag != tag) {
		log.Fatalf("wrong custom dispatch: %+v", custom)
	}
	switch kind {
	case 2:
		if result != nil || err == nil || err.Error() != "cipher: NewGCM requires 128-bit block cipher" || fallback.calls != 1 {
			log.Fatalf("wrong invalid block result: %v / %v", result, err)
		}
		return fmt.Sprintf("invalid:%d:%d", nonce, tag)
	case 4:
		if result != nil || err != hookError {
			log.Fatalf("custom error was not forwarded: %v / %v", result, err)
		}
		return fmt.Sprintf("custom-error:%d:%d", nonce, tag)
	}
	if err != nil || result == nil || result.NonceSize() != nonce || result.Overhead() != tag {
		log.Fatalf("wrong AEAD parameters for kind %d: %v / %v", kind, result, err)
	}
	route := "aes"
	if kind == 1 {
		route = "fallback"
		if fallback.calls != 1 || fmt.Sprintf("%T", result) != "*cipher.gcmFallback" {
			log.Fatalf("wrong fallback type or callback count: %T, %d", result, fallback.calls)
		}
	}
	if kind == 3 {
		route = "custom"
		if result != custom.result {
			log.Fatal("custom AEAD identity changed")
		}
	}
	return fmt.Sprintf("%s:%d:%d", route, result.NonceSize(), result.Overhead())
}

func main() {
	if len(os.Args) > 1 {
		enforced := os.Args[1] == "only"
		if fips140.Enforced() != enforced {
			log.Fatal("unexpected FIPS mode")
		}
		for kind := range 5 {
			fmt.Println(profile(kind, 12, 16, enforced, defaultSizes))
			for _, nonce := range nonceSizes {
				fmt.Println(profile(kind, nonce, 16, enforced, explicitNonce))
			}
			for _, tag := range tagSizes {
				fmt.Println(profile(kind, 12, tag, enforced, explicitTag))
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
		rows := strings.Fields(string(out))
		if len(rows) != 5*(1+len(nonceSizes)+len(tagSizes)) {
			log.Fatalf("FIPS %s: unexpected outcomes, got %q", mode, out)
		}
		expected = append(expected, rows...)
		for kind := range 5 {
			fmt.Fprintln(&wire, fips, kind)
			for _, nonce := range nonceSizes {
				fmt.Fprintln(&wire, fips, kind, nonce)
			}
			for _, tag := range tagSizes {
				fmt.Fprintln(&wire, fips, kind, 12, tag)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-cipher-new-gcm", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean GCM constructor profiles matched\n", len(expected))
}
