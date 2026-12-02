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
	Word  uint32
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	add := func(input []byte) {
		row := fixture{Input: input}
		if len(input) >= 4 {
			row.Word = binary.BigEndian.Uint32(input)
		}
		rows = append(rows, row)
		fmt.Fprint(&wire, len(input))
		for _, octet := range input {
			fmt.Fprint(&wire, " ", octet)
		}
		fmt.Fprintln(&wire)
	}
	for n := range 4 {
		add([]byte{0xff, 0x80, 1}[:n])
	}
	for _, word := range []uint32{0, 1, 0x80000000, 0xffffffff} {
		input := binary.BigEndian.AppendUint32(nil, word)
		add(input)
		add(append(bytes.Clone(input), 0x7f, 0x80))
	}
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 1))
		for range 20000 {
			input := make([]byte, 4+rng.IntN(9))
			for i := range input {
				input[i] = byte(rng.Uint32())
			}
			add(input)
		}
	}
	for i, got := range check.LeanRows("godiff-sha1-consume-uint32", len(rows), &wire) {
		row := rows[i]
		want := "short"
		if len(row.Input) >= 4 {
			var suffix []string
			for _, octet := range row.Input[4:] {
				suffix = append(suffix, strconv.Itoa(int(octet)))
			}
			want = fmt.Sprintf("%d|%s", row.Word, strings.Join(suffix, ","))
		}
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-sha1-consume-uint32-*")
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
	if err := os.Setenv("GOLEAN_SHA1_CONSUME_UINT32", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("crypto/sha1", "TestGoLeanSHA1ConsumeUint32", "difftest/crypto/sha1/consume-uint32/testdata/consume_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
