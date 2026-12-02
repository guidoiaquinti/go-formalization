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
	encodings := [][]byte{nil, {}}
	for _, size := range []int{1, 31, 32, 33, 65, 66, 67, 97, 132, 133, 134, 160} {
		encodings = append(encodings, bytes.Repeat([]byte{0xa5}, size))
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			raw := make([]byte, random.Intn(161))
			random.Read(raw)
			encodings = append(encodings, raw)
		}
	}
	var input bytes.Buffer
	fmt.Fprintln(&input, 0)
	for _, encoding := range encodings {
		fmt.Fprint(&input, 1)
		for i := range len(encoding) {
			fmt.Fprint(&input, " ", encoding[i])
		}
		fmt.Fprintln(&input)
	}
	for i, got := range check.LeanRows("godiff-ecdh-public-key-bytes", len(encodings)+1, &input) {
		want := "panic"
		if i > 0 {
			var output bytes.Buffer
			fmt.Fprint(&output, "ok")
			encoding := encodings[i-1]
			for j := range len(encoding) {
				fmt.Fprint(&output, " ", encoding[j])
			}
			want = output.String()
		}
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-ecdh-public-key-bytes-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	encodeErr := gob.NewEncoder(f).Encode(encodings)
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_ECDH_PUBLIC_BYTES", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/ecdh", "TestGoLeanPublicKeyBytes", "difftest/crypto/ecdh/public-key-bytes/testdata/public_key_bytes_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean key encoding profiles matched per method\n", len(encodings)+1)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
