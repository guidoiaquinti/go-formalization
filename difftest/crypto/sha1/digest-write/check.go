package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Input, Blocks          []byte
	Scratch, WantScratch   [64]byte
	Buffered, WantBuffered int
	Length, WantLength     uint64
}

func octets(input []byte) string {
	fields := make([]string, len(input))
	for i, b := range input {
		fields[i] = strconv.Itoa(int(b))
	}
	return strings.Join(fields, ",")
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for _, base := range []uint64{0, ^uint64(0) - 63} {
		for buffered := range 64 {
			for _, size := range []int{0, 1, 2, 63, 64, 65, 127, 128, 129} {
				row := fixture{Buffered: buffered, Length: base + uint64(buffered), Input: make([]byte, size)}
				for i := range row.Scratch {
					row.Scratch[i] = byte(i*7 + buffered)
				}
				for i := range row.Input {
					row.Input[i] = byte(i*11 + size)
				}
				combined := append(bytes.Clone(row.Scratch[:buffered]), row.Input...)
				row.WantBuffered = len(combined) % 64
				row.Blocks = combined[:len(combined)-row.WantBuffered]
				row.WantLength = row.Length + uint64(size)
				row.WantScratch = row.Scratch
				if buffered > 0 && len(row.Blocks) > 0 {
					copy(row.WantScratch[:], combined[:64])
				}
				copy(row.WantScratch[:], combined[len(row.Blocks):])
				rows = append(rows, row)
				fmt.Fprint(&wire, buffered, " ", row.Length)
				for _, b := range row.Scratch {
					fmt.Fprint(&wire, " ", b)
				}
				for _, b := range row.Input {
					fmt.Fprint(&wire, " ", b)
				}
				fmt.Fprintln(&wire)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-sha1-digest-write", len(rows), &wire) {
		row := rows[i]
		want := fmt.Sprintf("%d|%d|%d|%s|%s", len(row.Input), row.WantLength, row.WantBuffered,
			octets(row.WantScratch[:]), octets(row.Blocks))
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-sha1-digest-write-*")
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
	if err := os.Setenv("GOLEAN_SHA1_DIGEST_WRITE", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("crypto/sha1", "TestGoLeanSHA1DigestWrite", "difftest/crypto/sha1/digest-write/testdata/write_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
