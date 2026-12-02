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
	Key, IV []byte
	Prefix  uint32
	Mask    uint64
}

func run() error {
	var input bytes.Buffer
	var fixture []fixtureRow
	var expected []string
	record := func(key, iv []byte) {
		row := fixtureRow{Key: key, IV: iv}
		var want string
		switch {
		case len(key) == 0:
			want = "nil"
		case len(iv) != 12:
			want = "length"
		default:
			row.Prefix = binary.BigEndian.Uint32(iv[:4])
			row.Mask = binary.BigEndian.Uint64(iv[4:])
			want = fmt.Sprintf("%d 12 16 true %d %d 0", len(key), row.Prefix, row.Mask)
		}
		fmt.Fprint(&input, len(key))
		for _, b := range iv {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		fixture = append(fixture, row)
		expected = append(expected, want)
	}
	for length := 0; length <= 24; length++ {
		for _, size := range []int{0, 16, 24, 32} {
			record(make([]byte, size), make([]byte, length))
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			key, iv := make([]byte, 16+8*(i%3)), make([]byte, 12)
			random.Read(key)
			random.Read(iv)
			record(key, iv)
		}
	}
	f, err := os.CreateTemp("", "golean-gcm-for-quic-*")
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
	if err := os.Setenv("GOLEAN_GCM_FOR_QUIC", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes/gcm", "TestGoLeanGCMForQUIC", "difftest/crypto/internal/fips140/aes/gcm/new-gcm-for-quic/testdata/quic_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-gcm-for-quic", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean QUIC GCM constructor cases matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
