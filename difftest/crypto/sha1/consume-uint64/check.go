package main

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Input []byte
	Word  uint64
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	add := func(input []byte) {
		row := fixture{Input: input}
		if len(input) >= 8 {
			row.Word = binary.BigEndian.Uint64(input)
		}
		rows = append(rows, row)
		fmt.Fprint(&wire, len(input))
		for _, octet := range input {
			fmt.Fprint(&wire, " ", octet)
		}
		fmt.Fprintln(&wire)
	}
	for n := range 8 {
		add([]byte{0xff, 0x80, 1, 0x74, 0x33, 0, 0x99}[:n])
	}
	for _, word := range []uint64{0, 1, 0x8000000000000000, 0xffffffffffffffff} {
		input := binary.BigEndian.AppendUint64(nil, word)
		add(input)
		add(append(bytes.Clone(input), 0x7f, 0x80))
	}
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 1))
		for range 20000 {
			input := make([]byte, 8+rng.IntN(9))
			for i := range input {
				input[i] = byte(rng.Uint64())
			}
			add(input)
		}
	}
	for i, got := range check.LeanRows("godiff-sha1-consume-uint64", len(rows), &wire) {
		row := rows[i]
		want := "short"
		if len(row.Input) >= 8 {
			var suffix []string
			for _, octet := range row.Input[8:] {
				suffix = append(suffix, strconv.Itoa(int(octet)))
			}
			want = fmt.Sprintf("%d|%s", row.Word, strings.Join(suffix, ","))
		}
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-sha1-consume-uint64-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_SHA1_CONSUME_UINT64", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("crypto/sha1", "TestGoLeanSHA1ConsumeUint64", "difftest/crypto/sha1/consume-uint64/testdata/consume_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
