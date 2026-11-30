package main

import (
	"crypto/aes"
	"crypto/cipher"
	"fmt"
	"log"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	// NewGCMWithRandomNonce documents a 28-byte expansion.
	const want = 28
	const wantNonceSize = 0
	model := check.LeanRows("godiff-gcm-random-nonce-overhead", 1, nil)[0]
	if model != strconv.Itoa(want) {
		log.Fatalf("Lean overhead %q, expected %d", model, want)
	}
	nonceSize := check.LeanRows("godiff-gcm-random-nonce-overhead", 1, nil, "nonce-size")[0]
	if nonceSize != strconv.Itoa(wantNonceSize) {
		log.Fatalf("Lean nonce size %q, expected %d", nonceSize, wantNonceSize)
	}
	for _, size := range []int{16, 24, 32} {
		block, err := aes.NewCipher(make([]byte, size))
		if err != nil {
			log.Fatal(err)
		}
		aead, err := cipher.NewGCMWithRandomNonce(block)
		if err != nil {
			log.Fatal(err)
		}
		if got := aead.NonceSize(); got != wantNonceSize {
			log.Fatalf("AES-%d: Go nonce size %d, expected %d", size*8, got, wantNonceSize)
		}
		if got := aead.Overhead(); got != want {
			log.Fatalf("AES-%d: Go overhead %d, expected %d", size*8, got, want)
		}
	}
	fmt.Printf("Go and Lean agree with the documented nonce argument size and overhead for all three AES key sizes: %d and %d bytes\n", wantNonceSize, want)
}
