package main

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixtureRow struct {
	Profile int
	Nonce   []byte
	Prefix  uint32
	Mask    uint64
}

func run() error {
	var input bytes.Buffer
	var fixture []fixtureRow
	var expected []string
	record := func(profile int, nonce []byte) {
		row := fixtureRow{Profile: profile, Nonce: nonce}
		var want string
		switch {
		case len(nonce) != 12:
			want = "length"
		case profile == 0:
			want = "nil"
		case profile == 2:
			want = "ready"
		default:
			row.Prefix = binary.BigEndian.Uint32(nonce[:4])
			row.Mask = binary.BigEndian.Uint64(nonce[4:])
			want = fmt.Sprintf("true %d %d 19", row.Prefix, row.Mask)
		}
		fmt.Fprint(&input, profile)
		for _, b := range nonce {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		fixture = append(fixture, row)
		expected = append(expected, want)
	}
	for length := 0; length <= 24; length++ {
		for profile := range 3 {
			record(profile, make([]byte, length))
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			nonce := make([]byte, 12)
			random.Read(nonce)
			record(1, nonce)
		}
	}
	f, err := os.CreateTemp("", "golean-gcm-set-nonce-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	encodeErr := gob.NewEncoder(f).Encode(fixture)
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_GCM_SET_NONCE", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes/gcm", "TestGoLeanSetNoncePrefixAndMask", "difftest/crypto/internal/fips140/aes/gcm/set-nonce-prefix-and-mask/testdata/set_nonce_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-gcm-set-nonce-prefix-and-mask", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean nonce setter cases matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
