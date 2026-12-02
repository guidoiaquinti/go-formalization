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

type fixture struct {
	Words [5]uint32
	Input []byte
}

func run() error {
	rows := []fixture{{
		Words: [5]uint32{0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0},
		Input: append([]byte{128}, make([]byte, 63)...),
	}}
	boundaries := []int{0, 1, 62, 63, 64, 65, 66, 127, 128, 129, 191, 192, 193, 255, 256, 257}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			size := random.Intn(384)
			if i < len(boundaries) {
				size = boundaries[i]
			}
			row := fixture{
				Words: [5]uint32{random.Uint32(), random.Uint32(), random.Uint32(), random.Uint32(), random.Uint32()},
				Input: make([]byte, size),
			}
			if _, err := random.Read(row.Input); err != nil {
				return err
			}
			rows = append(rows, row)
		}
	}
	f, err := os.CreateTemp("", "golean-sha1-block-fixture-*")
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
	resultPath := f.Name() + "-out"
	defer os.Remove(resultPath)
	if err := os.Setenv("GOLEAN_SHA1_BLOCK_FIXTURE", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/sha1", "TestGoLeanSHA1BlockGeneric", "difftest/crypto/sha1/block-generic/testdata/block_test.go"); err != nil {
		return err
	}
	result, err := os.Open(resultPath)
	if err != nil {
		return err
	}
	defer result.Close()
	var expected [][5]uint32
	if err := gob.NewDecoder(result).Decode(&expected); err != nil {
		return err
	}
	if len(expected) != len(rows) {
		return fmt.Errorf("Go returned %d results for %d profiles", len(expected), len(rows))
	}
	var wire bytes.Buffer
	for _, row := range rows {
		fmt.Fprintf(&wire, "%d %d %d %d %d", row.Words[0], row.Words[1], row.Words[2], row.Words[3], row.Words[4])
		for _, b := range row.Input {
			fmt.Fprintf(&wire, " %d", b)
		}
		fmt.Fprintln(&wire)
	}
	for i, got := range check.LeanRows("godiff-sha1-block-generic", len(rows), &wire) {
		w := expected[i]
		want := fmt.Sprintf("%d %d %d %d %d", w[0], w[1], w[2], w[3], w[4])
		if got != want {
			return fmt.Errorf("row %d, words %x, input %x: Lean %q, want %q", i, rows[i].Words, rows[i].Input, got, want)
		}
	}
	fmt.Printf("%d Lean compression results match Go\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
