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
	Words   [5]uint32
	Length  uint64
	Scratch [64]byte
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			base := random.Uint64() &^ 63
			switch {
			case i < 64:
				base = 0
			case i < 128:
				base = ^uint64(63)
			}
			row := fixture{
				Words:  [5]uint32{random.Uint32(), random.Uint32(), random.Uint32(), random.Uint32(), random.Uint32()},
				Length: base | uint64(i%64),
			}
			if _, err := random.Read(row.Scratch[:]); err != nil {
				return err
			}
			rows = append(rows, row)
			fmt.Fprintf(&wire, "%d %d %d %d %d %d", row.Words[0], row.Words[1],
				row.Words[2], row.Words[3], row.Words[4], row.Length)
			for _, b := range row.Scratch {
				fmt.Fprintf(&wire, " %d", b)
			}
			fmt.Fprintln(&wire)
		}
	}
	f, err := os.CreateTemp("", "golean-sha1-const-sum-*")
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
	defer os.Remove(f.Name() + "-out")
	if err := os.Setenv("GOLEAN_SHA1_CONST_SUM", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/sha1", "TestGoLeanSHA1ConstSum", "difftest/crypto/sha1/digest-const-sum/testdata/sum_test.go"); err != nil {
		return err
	}
	result, err := os.Open(f.Name() + "-out")
	if err != nil {
		return err
	}
	defer result.Close()
	var expected []string
	if err := gob.NewDecoder(result).Decode(&expected); err != nil {
		return err
	}
	if len(expected) != len(rows) {
		return fmt.Errorf("Go returned %d results for %d profiles", len(expected), len(rows))
	}
	for i, got := range check.LeanRows("godiff-sha1-digest-const-sum", len(rows), &wire) {
		if got != expected[i] {
			return fmt.Errorf("row %d %+v: Lean %q, want %q", i, rows[i], got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean constant-time finalization results matched\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
