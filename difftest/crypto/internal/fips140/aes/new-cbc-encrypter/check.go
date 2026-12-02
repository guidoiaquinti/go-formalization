package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	IV  [16]byte
	Key []byte
}

func run() error {
	rows := []fixture{{}}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			row := fixture{Key: make([]byte, 16+8*(i%3))}
			random.Read(row.IV[:])
			random.Read(row.Key)
			rows = append(rows, row)
		}
	}
	f, err := os.CreateTemp("", "golean-aes-new-cbc-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	encodeErr := gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_AES_NEW_CBC", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes", "TestGoLeanNewCBCEncrypter", "difftest/crypto/internal/fips140/aes/new-cbc-encrypter/testdata/new_cbc_test.go"); err != nil {
		return err
	}
	var wire bytes.Buffer
	expected := make([]string, len(rows))
	for i, row := range rows {
		present := 1
		if row.Key == nil {
			present = 0
		}
		fmt.Fprint(&wire, present)
		octets := make([]string, 0, len(row.IV)+len(row.Key))
		for _, data := range [][]byte{row.IV[:], row.Key} {
			for _, b := range data {
				octet := strconv.Itoa(int(b))
				fmt.Fprint(&wire, " ", octet)
				octets = append(octets, octet)
			}
		}
		fmt.Fprintln(&wire)
		expected[i] = strings.Join(octets, ",")
		if present == 0 {
			expected[i] = "panic"
		}
	}
	for i, got := range check.LeanRows("godiff-fips-aes-new-cbc-encrypter", len(rows), &wire) {
		if got != expected[i]+";"+expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean AES CBC constructor profiles matched per method\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
