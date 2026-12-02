package main

import (
	"bytes"
	"crypto/aes"
	"encoding/hex"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func decode(value string) []byte {
	decoded, err := hex.DecodeString(value)
	if err != nil {
		log.Fatal(err)
	}
	return decoded
}

func checkKnownAnswers() {
	message := decode("00112233445566778899aabbccddeeff")
	for _, v := range []struct{ key, ciphertext string }{
		{"000102030405060708090a0b0c0d0e0f", "69c4e0d86a7b0430d8cdb78070b4c55a"},
		{"000102030405060708090a0b0c0d0e0f1011121314151617", "dda97ca4864cdfe06eaf70a0ec0d7191"},
		{"000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f", "8ea2b7ca516745bfeafc49904b496089"},
	} {
		block, err := aes.NewCipher(decode(v.key))
		if err != nil {
			log.Fatal(err)
		}
		ciphertext := make([]byte, aes.BlockSize)
		block.Encrypt(ciphertext, message)
		plain := make([]byte, aes.BlockSize)
		block.Decrypt(plain, ciphertext)
		if !bytes.Equal(ciphertext, decode(v.ciphertext)) || !bytes.Equal(plain, message) {
			log.Fatalf("known-answer mismatch for key %s: %x / %x", v.key, ciphertext, plain)
		}
	}
}

func main() {
	checkKnownAnswers()
	var wire bytes.Buffer
	var expected []string
	add := func(key []byte) {
		size := len(key)
		fmt.Fprintf(&wire, "%d %d", strconv.IntSize, size)
		for _, b := range key {
			fmt.Fprintf(&wire, " %d", b)
		}
		fmt.Fprintln(&wire)
		block, err := aes.NewCipher(key)
		switch size {
		case 16, 24, 32:
			if err != nil || block == nil || block.BlockSize() != 16 {
				log.Fatalf("key %x: block %v, error %v", key, block, err)
			}
			var plaintext, prior, after [16]byte
			block.Encrypt(prior[:], plaintext[:])
			octets := make([]string, size)
			for i, b := range key {
				octets[i] = strconv.Itoa(int(b))
				key[i] ^= 0xff
			}
			block.Encrypt(after[:], plaintext[:])
			if after != prior {
				log.Fatalf("key mutation changed the constructed cipher for size %d", size)
			}
			expected = append(expected, "16:"+strings.Join(octets, ","))
		default:
			want := fmt.Sprintf("crypto/aes: invalid key size %d", size)
			if typed, ok := err.(aes.KeySizeError); block != nil || !ok || int(typed) != size || typed.Error() != want {
				log.Fatalf("key size %d: block %v, error %T %v", size, block, err, err)
			}
			expected = append(expected, want)
		}
	}
	add(nil)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			size := i % 97
			if i%2 == 0 {
				size = 16 + 8*(i%3)
			}
			key := make([]byte, size)
			if _, err := random.Read(key); err != nil {
				log.Fatal(err)
			}
			add(key)
		}
	}
	if err := checkInternal(wire.Bytes()); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-aes-new-cipher", len(expected), &wire) {
		outlined := expected[i]
		if strings.HasPrefix(outlined, "16:") {
			outlined = "7:" + outlined
		}
		if got != expected[i]+"|"+expected[i]+"|"+outlined {
			log.Fatalf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean AES constructor cases matched per declaration, plus three Go cipher known answers\n", len(expected))
}

func checkInternal(wire []byte) error {
	f, err := os.CreateTemp("", "golean-aes-new-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(wire)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_AES_NEW", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("crypto/internal/fips140/aes", "TestGoLeanAESNew", "difftest/crypto/aes/new-cipher/testdata/internal_new_test.go")
}
