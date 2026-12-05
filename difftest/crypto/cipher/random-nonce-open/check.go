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

func invoke(a cipher.AEAD, dst, nonce, ciphertext, aad []byte) (out []byte, err error, raised any) {
	defer func() { raised = recover() }()
	out, err = a.Open(dst, nonce, ciphertext, aad)
	return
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
	ref, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}

	var wire bytes.Buffer
	var expected []string
	record := func(profile int, plaintext []byte) error {
		size := len(plaintext)
		frame := make([]byte, 12, size+28)
		aad := []byte{0x42}
		frame = ref.Seal(frame, frame[:12], plaintext, aad)
		backing := append([]byte{0xa5}, frame...)
		dst := backing[:1]
		var nonce []byte
		switch profile {
		case 0:
			dst = dst[:1:1]
		case 1:
			frame = backing[1:]
		case 2, 4:
			frame = backing[1:]
			dst = backing[:2]
			if profile == 4 {
				nonce = []byte{1}
			}
		case 3:
			backing[1] = 0x42
			aad = backing[1:2]
		case 5:
			frame[len(frame)-1] ^= 1
		case 6:
			frame = frame[:27]
		}
		before := bytes.Clone(backing)
		out, gotErr, raised := invoke(wrapped, dst, nonce, frame, aad)
		var wantPanic string
		switch profile {
		case 2:
			wantPanic = "crypto/cipher: invalid buffer overlap of output and input"
		case 3:
			wantPanic = "crypto/cipher: invalid buffer overlap of output and additional data"
		case 4:
			wantPanic = "crypto/cipher: non-empty nonce passed to GCMWithRandomNonce"
		}
		switch {
		case wantPanic != "":
			if raised != wantPanic || out != nil || gotErr != nil || !bytes.Equal(backing, before) {
				return fmt.Errorf("profile %d: unexpected panic or mutation: %v", profile, raised)
			}
			expected = append(expected, wantPanic)
		case profile >= 5:
			if raised != nil || out != nil || gotErr == nil || gotErr.Error() != "cipher: message authentication failed" ||
				(profile == 6 && !bytes.Equal(backing, before)) {
				return fmt.Errorf("profile %d: unexpected authentication outcome: %x %v %v", profile, out, gotErr, raised)
			}
			expected = append(expected, "authentication failure")
		default:
			if raised != nil || gotErr != nil || len(out) != size+1 || out[0] != 0xa5 ||
				!bytes.Equal(out[1:], plaintext) || (profile == 1 && &out[0] != &backing[0]) ||
				(profile == 0 && size != 0 && &out[0] == &backing[0]) {
				return fmt.Errorf("profile %d: unexpected result: %x %v %v", profile, out, gotErr, raised)
			}
			expected = append(expected, fmt.Sprintf("%d 165", size+1))
		}
		fmt.Fprintln(&wire, profile, size)
		return nil
	}
	for _, size := range []int{0, 1, 15, 16, 17, 32, 33} {
		for profile := range 7 {
			if size == 0 && (profile == 2 || profile == 3) {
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
			if err := record(i%7, plaintext); err != nil {
				return fmt.Errorf("seed %d row %d: %w", seed, i, err)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-cipher-random-nonce-open", len(expected), &wire) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean random-nonce GCM Open profiles matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
