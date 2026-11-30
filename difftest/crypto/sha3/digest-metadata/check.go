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
	Mode, Kind, Callback int
	Input                []byte
	Want                 string
}

func wire(size, domain int, input []byte) string {
	parts := make([]string, len(input))
	for i, v := range input {
		parts[i] = strconv.Itoa(int(v))
	}
	return fmt.Sprintf("%d,%d,%d:%s", size, 200-2*size, domain, strings.Join(parts, ","))
}

func expected(r fixture) string {
	sizes := []int{32, 28, 32, 48, 64}
	fixed := []string{wire(28, 6, nil), wire(32, 6, nil), wire(48, 6, nil), wire(64, 6, nil), wire(32, 1, nil), wire(64, 1, nil),
		wire(28, 6, nil), wire(32, 6, nil), wire(48, 6, nil), wire(64, 6, nil)}
	initial := r.Input
	if r.Mode == 0 {
		initial = nil
	}
	size := sizes[r.Mode]
	state, zero := wire(size, 6, initial), wire(size, 6, nil)
	linked := "true:" + state
	if r.Kind == 1 {
		linked = "panic:nil"
	}
	meta := append(fixed, state, fmt.Sprintf("%d:%s", size, state), fmt.Sprintf("%d:%s", 200-2*size, state), zero,
		linked, zero, "true:"+state, fmt.Sprintf("%d,%d", size, 200-2*size))
	result := linked
	switch {
	case r.Kind == 2:
		result = "nil"
	case r.Kind > 2:
		result = fmt.Sprintf("same:%d", r.Kind)
	}
	wrapped := result
	switch r.Callback {
	case 1:
		wrapped = "panic:callback"
	case 2:
		wrapped = "panic:nil"
	}
	return strings.Join(meta, "|") + "#" + strings.Join([]string{linked, result, wrapped, wrapped}, "|")
}

func main() {
	var rows []fixture
	for mode := range 5 {
		for kind := range 6 {
			for callback := range 3 {
				for _, input := range [][]byte{nil, {0}, {1}, {255}, {0, 1, 2, 255}, bytes.Repeat([]byte{165}, 31)} {
					rows = append(rows, fixture{Mode: mode, Kind: kind, Callback: callback, Input: input})
				}
			}
		}
	}
	for b := range 256 {
		for mode := range 5 {
			rows = append(rows, fixture{Mode: mode, Kind: b % 6, Callback: b % 3, Input: []byte{byte(b)}})
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			row := fixture{Mode: random.Intn(5), Kind: random.Intn(6), Callback: random.Intn(3), Input: make([]byte, random.Intn(32))}
			_, err := random.Read(row.Input)
			must(err)
			rows = append(rows, row)
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		fmt.Fprint(&input, r.Mode, " ", r.Kind, " ", r.Callback)
		for _, b := range r.Input {
			fmt.Fprint(&input, " ", b)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-sha3-metadata")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-crypto-sha3-digest-metadata", len(rows), &input) {
		row := rows[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(enc.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CRYPTO_SHA3_META", file.Name()))
	must(check.TestInPackage("crypto/sha3", "TestGoLeanSHA3Metadata", "difftest/crypto/sha3/digest-metadata/testdata/metadata_test.go"))
	must(check.TestInPackage("crypto/internal/fips140hash", "TestGoLeanSHA3Unwrap", "difftest/crypto/sha3/digest-metadata/testdata/unwrap_test.go"))
	fmt.Printf("%d SHA3 metadata cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
