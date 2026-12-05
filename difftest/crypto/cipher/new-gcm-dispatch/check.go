package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var expected []string
	for strict, policy := range []string{"off", "only"} {
		if err := os.Setenv("GODEBUG", "fips140="+policy); err != nil {
			log.Fatal(err)
		}
		if err := check.TestInPackage("crypto/cipher", "TestGoLeanGCMDispatch",
			"difftest/crypto/cipher/new-gcm-dispatch/testdata/dispatch_test.go"); err != nil {
			log.Fatal(err)
		}
		for kind := range 5 {
			for _, nonce := range []int{math.MinInt, 0, 1, 12, math.MaxInt} {
				for _, tag := range []int{math.MinInt, 11, 12, 13, 14, 15, 16, 17, math.MaxInt} {
					fmt.Fprintln(&wire, strict, kind, nonce, tag)
					var want string
					switch {
					case strict == 1 && kind != 0:
						want = "crypto/cipher: use of GCM with non-AES ciphers is not allowed in FIPS 140-only mode"
					case tag < 12 || tag > 16:
						want = "cipher: incorrect tag size given to GCM"
					case nonce <= 0:
						want = "cipher: the nonce can't have zero length"
					case kind == 2:
						want = "cipher: NewGCM requires 128-bit block cipher"
					case kind == 4:
						want = "custom failure"
					default:
						want = fmt.Sprintf("%s %d %d", []string{"aes", "fallback", "", "custom"}[kind], nonce, tag)
					}
					expected = append(expected, want)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-cipher-gcm-dispatch", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean internal GCM dispatch profiles matched\n", len(expected))
}
