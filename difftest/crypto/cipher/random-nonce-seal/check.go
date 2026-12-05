package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"fmt"
	"log"
	"math/rand"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func invoke(a cipher.AEAD, dst, nonce, plaintext, aad []byte) (out []byte, raised any) {
	defer func() { raised = recover() }()
	return a.Seal(dst, nonce, plaintext, aad), nil
}

func run() error {
	block, err := aes.NewCipher(make([]byte, 16))
	if err != nil {
		return err
	}
	wrapped, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return err
	}
	reference, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	var wire bytes.Buffer
	var expected []string
	record := func(profile int, plaintext []byte) error {
		size := len(plaintext)
		backing := make([]byte, size+30)
		backing[0] = 0xa5
		dst := backing[:1]
		aad := []byte{0x42}
		var nonce []byte
		switch profile {
		case 0:
			dst = dst[:1:1]
		case 1:
			copy(backing[1:], plaintext)
			plaintext = backing[1 : 1+size]
		case 2, 4:
			copy(backing[2:], plaintext)
			plaintext = backing[2 : 2+size]
			if profile == 4 {
				nonce = []byte{1}
			}
		case 3:
			backing[1] = 0x42
			aad = backing[1:2]
		}
		original := bytes.Clone(plaintext)
		originalAAD := bytes.Clone(aad)
		before := bytes.Clone(backing)
		out, panicValue := invoke(wrapped, dst, nonce, plaintext, aad)
		var wantPanic string
		switch profile {
		case 2:
			wantPanic = "crypto/cipher: invalid buffer overlap of output and input"
		case 3:
			wantPanic = "crypto/cipher: invalid buffer overlap of output and additional data"
		case 4:
			wantPanic = "crypto/cipher: non-empty nonce passed to GCMWithRandomNonce"
		}
		if wantPanic != "" {
			if panicValue != wantPanic || out != nil || !bytes.Equal(backing, before) {
				return fmt.Errorf("profile %d: unexpected panic or mutation: %v", profile, panicValue)
			}
			expected = append(expected, wantPanic)
		} else {
			if panicValue != nil || len(out) != size+29 || out[0] != 0xa5 ||
				(profile == 1 && &out[0] != &backing[0]) || (profile == 0 && &out[0] == &backing[0]) {
				return fmt.Errorf("profile %d: unexpected output shape or panic: %v", profile, panicValue)
			}
			if !bytes.Equal(out[13:], reference.Seal(nil, out[1:13], original, originalAAD)) {
				return fmt.Errorf("profile %d: ciphertext and tag disagree with the nonce-prefixed reference", profile)
			}
			expected = append(expected, fmt.Sprintf("%d 165 18", size+29))
		}
		fmt.Fprintln(&wire, profile, size)
		return nil
	}
	for _, size := range []int{0, 1, 15, 16, 17, 32, 33} {
		for profile := range 5 {
			if size == 0 && profile == 2 {
				continue
			}
			if err := record(profile, bytes.Repeat([]byte{0x31}, size)); err != nil {
				return err
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			plaintext := make([]byte, 1+random.Intn(80))
			random.Read(plaintext)
			if err := record(i%5, plaintext); err != nil {
				return fmt.Errorf("seed %d row %d: %w", seed, i, err)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-cipher-random-nonce-seal", len(expected), &wire) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean random-nonce GCM Seal profiles matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
