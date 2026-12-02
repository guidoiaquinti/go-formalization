package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/gcmref"
)

type fixtureRow struct {
	Key             [16]byte
	Inputs          [][]byte
	Alias           bool
	Output, Wrapped [16]byte
}

func number(data []byte) *big.Int { return new(big.Int).SetBytes(data) }

func run() error {
	var input bytes.Buffer
	var fixture []fixtureRow
	record := func(key [16]byte, inputs [][]byte, alias bool) {
		wrapped := gcmref.Hash(key, inputs)
		output := wrapped
		aliasFlag := 0
		if alias {
			output = [16]byte{}
			aliasFlag = 1
		}
		fmt.Fprint(&input, number(key[:]), " ", aliasFlag)
		for _, slice := range inputs {
			fmt.Fprint(&input, " ", len(slice), " ", number(slice))
		}
		fmt.Fprintln(&input)
		fixture = append(fixture, fixtureRow{key, inputs, alias, output, wrapped})
	}
	key := [16]byte{0x80}
	record(key, nil, false)
	record(key, [][]byte{{1}, {2}, {}}, false)
	record(key, [][]byte{{1, 2}}, false)
	record(key, [][]byte{{1, 2}}, true)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			random.Read(key[:])
			inputs := make([][]byte, random.Intn(4))
			for j := range inputs {
				inputs[j] = make([]byte, random.Intn(33))
				random.Read(inputs[j])
			}
			record(key, inputs, i%17 == 0)
		}
	}
	f, err := os.CreateTemp("", "golean-ghash-*")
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
	if err := os.Setenv("GOLEAN_GHASH", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes/gcm", "TestGoLeanGhash", "difftest/crypto/internal/fips140/aes/gcm/ghash/testdata/ghash_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-ghash", len(fixture), &input) {
		row := fixture[i]
		want := fmt.Sprintf("%s|%s|false", number(row.Output[:]), number(row.Wrapped[:]))
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d Go and Lean outputs matched per GHASH entry point\n", len(fixture))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
