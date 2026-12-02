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
	Key, IV   []byte
	Low, High uint64
}

func run() error {
	var input bytes.Buffer
	var fixture []fixtureRow
	var expected []string
	record := func(key, iv []byte) {
		row := fixtureRow{Key: key, IV: iv}
		want := "bad IV length"
		if len(iv) == 16 {
			if len(key) == 0 {
				want = "nil block"
			} else {
				row.High = binary.BigEndian.Uint64(iv[:8])
				row.Low = binary.BigEndian.Uint64(iv[8:])
				want = fmt.Sprintf("%d %d %d 0", len(key), row.Low, row.High)
			}
		}
		fmt.Fprint(&input, len(key))
		for _, b := range iv {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		fixture = append(fixture, row)
		expected = append(expected, want)
	}
	for length := 0; length <= 32; length++ {
		record(nil, make([]byte, length))
		record(make([]byte, 16), make([]byte, length))
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			key := make([]byte, 16+8*(i%3))
			iv := make([]byte, 16)
			random.Read(key)
			random.Read(iv)
			record(key, iv)
		}
	}
	f, err := os.CreateTemp("", "golean-fips-aes-new-ctr-*")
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
	if err := os.Setenv("GOLEAN_FIPS_AES_NEW_CTR", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes", "TestGoLeanFIPSAESNewCTR", "difftest/crypto/internal/fips140/aes/new-ctr/testdata/new_ctr_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-fips-aes-new-ctr", len(expected), &input) {
		want := expected[i] + "|" + expected[i]
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d Go and Lean AES CTR cases matched per CTR constructor\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
