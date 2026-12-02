package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixtureRow struct {
	Block, Shifted [16]byte
	Carry          byte
}

func run() error {
	var input bytes.Buffer
	var fixture []fixtureRow
	var expected []string
	mask := new(big.Int).Lsh(big.NewInt(1), 128)
	mask.Sub(mask, big.NewInt(1))
	record := func(block [16]byte) {
		value := new(big.Int).SetBytes(block[:])
		value.Lsh(value, 1)
		row := fixtureRow{Block: block, Carry: byte(value.Bit(128))}
		value.And(value, mask).FillBytes(row.Shifted[:])
		fields := []string{strconv.Itoa(int(row.Carry))}
		for i, b := range block {
			if i != 0 {
				input.WriteByte(' ')
			}
			fmt.Fprint(&input, b)
			fields = append(fields, strconv.Itoa(int(row.Shifted[i])))
		}
		input.WriteByte('\n')
		fixture = append(fixture, row)
		expected = append(expected, strings.Join(fields, " "))
	}
	for i := range 16 {
		for value := range 256 {
			var block [16]byte
			block[i] = byte(value)
			record(block)
		}
	}
	var ones [16]byte
	for i := range ones {
		ones[i] = 0xff
	}
	record(ones)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			var block [16]byte
			random.Read(block[:])
			record(block)
		}
	}
	f, err := os.CreateTemp("", "golean-cmac-shift-left-*")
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
	if err := os.Setenv("GOLEAN_CMAC_SHIFT_LEFT", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes/gcm", "TestGoLeanCMACShiftLeft", "difftest/crypto/internal/fips140/aes/gcm/shift-left/testdata/shift_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-gcm-shift-left", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean CMAC shifts matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
