package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type profile struct {
	Source      uint64
	Permutation []byte
	Expected    uint64
	Initial     uint64
	Final       uint64
}

// Each row of the permutation reads one bit position across all eight bytes.
func initialPermutation(source uint64) uint64 {
	var result uint64
	for _, bit := range []uint{6, 4, 2, 0, 7, 5, 3, 1} {
		for byteIndex := range 8 {
			result = result<<1 | (source>>(8*uint(byteIndex)+bit))&1
		}
	}
	return result
}

// Read the transposed rows back into their original byte positions.
func finalPermutation(source uint64) uint64 {
	var result uint64
	for row, bit := range []uint{6, 4, 2, 0, 7, 5, 3, 1} {
		for column := range 8 {
			selected := (source >> (63 - (8*row + column))) & 1
			result |= selected << (8*uint(column) + bit)
		}
	}
	return result
}

func run() error {
	var wire bytes.Buffer
	var rows []profile
	record := func(source uint64, permutation []byte) {
		fmt.Fprint(&wire, source)
		var expected uint64
		for _, index := range permutation {
			fmt.Fprint(&wire, " ", index)
			expected = expected<<1 | (source>>index)&1
		}
		fmt.Fprintln(&wire)
		rows = append(rows, profile{source, permutation, expected, initialPermutation(source), finalPermutation(source)})
	}
	record(math.MaxUint64, nil)
	record(1, []byte{0, 64, 0})
	record(0x0123456789abcdef, nil)
	record(0xcc00ccfff0aaf0aa, nil)
	for _, length := range []int{1, 28, 32, 48, 56, 63, 64, 65, 128} {
		table := make([]byte, length)
		for i := range table {
			table[i] = byte(i)
		}
		for bit := range 64 {
			record(uint64(1)<<bit, table)
		}
		record(math.MaxUint64, table)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			table := make([]byte, random.Intn(129))
			limit := 64
			if i%2 == 0 {
				limit = 256
			}
			for j := range table {
				table[j] = byte(random.Intn(limit))
			}
			record(random.Uint64(), table)
		}
	}
	f, err := os.CreateTemp("", "golean-des-permute-block-*")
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
	if err := os.Setenv("GOLEAN_DES_PERMUTE_BLOCK", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/des", "TestGoLeanDESPermuteBlock", "difftest/crypto/des/permute-block/testdata/permute_block_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-des-permute-block", len(rows), &wire) {
		want := strconv.FormatUint(rows[i].Expected, 10) + "|" + strconv.FormatUint(rows[i].Initial, 10) + "|" + strconv.FormatUint(rows[i].Final, 10)
		if got != want {
			return fmt.Errorf("row %d, permuteBlock(%#x, %v): Lean %q, want %s", i, rows[i].Source, rows[i].Permutation, got, want)
		}
	}
	fmt.Printf("%d Go and Lean DES block permutation profiles matched per function\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
