package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	var keys [][]byte
	add := func(key []byte) {
		fmt.Fprintln(&input, len(key))
		keys = append(keys, key)
	}
	add(nil)
	for _, size := range []int{16, 24, 32} {
		add(make([]byte, size))
		add(bytes.Repeat([]byte{0xff}, size))
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			key := make([]byte, 16+8*(i%3))
			random.Read(key)
			add(key)
		}
	}
	f, err := os.CreateTemp("", "golean-aes-gcm-ssh-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	encodeErr := gob.NewEncoder(f).Encode(keys)
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_AES_GCM_SSH", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes/gcm", "TestGoLeanAESGCMForSSH", "difftest/crypto/internal/fips140/aes/gcm/new-gcm-for-ssh/testdata/ssh_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-gcm-for-ssh", len(keys), &input) {
		want := "nil|nil|nil|nil|nil|nil"
		if len(keys[i]) != 0 {
			unset := fmt.Sprintf("%d 12 16 false 0 false 0 0", len(keys[i]))
			zeroOrigin := fmt.Sprintf("%d 12 16 false 0 true 0 0", len(keys[i]))
			xorCounter := fmt.Sprintf("%d 12 16 false 0 0 0", len(keys[i]))
			want = unset + "|" + zeroOrigin + "|" + unset + "|" + xorCounter + "|" + xorCounter + "|" + xorCounter
		}
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d Go and Lean cases matched per counter-nonce GCM constructor\n", len(keys))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
