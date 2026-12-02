package main

import (
	"bytes"
	"encoding/binary"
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
			row := fixture{Buffered: buffered, Length: base + uint64(buffered)}
			for i := range row.Scratch {
				row.Scratch[i] = byte(i*7 + buffered)
			}
			blocks := make([]byte, 64)
			if buffered >= 56 {
				blocks = make([]byte, 128)
			}
			copy(blocks, row.Scratch[:buffered])
			blocks[buffered] = 128
			binary.BigEndian.PutUint64(blocks[len(blocks)-8:], row.Length*8)
			row.Blocks = blocks
			row.Input = blocks[buffered:]
			row.WantLength = row.Length + uint64(len(row.Input))
			row.WantScratch = row.Scratch
			if buffered != 0 {
				copy(row.WantScratch[:], blocks[:64])
			}
			rows = append(rows, row)
			fmt.Fprint(&wire, buffered, " ", row.Length)
			for _, b := range row.Scratch {
				fmt.Fprint(&wire, " ", b)
			}
			fmt.Fprintln(&wire)
		}
	}
	for i, got := range check.LeanRows("godiff-sha1-digest-check-sum", len(rows), &wire) {
		row := rows[i]
		want := fmt.Sprintf("%d|%d|%d|%s|%s", len(row.Input), row.WantLength, row.WantBuffered,
			octets(row.WantScratch[:]), octets(row.Blocks))
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-sha1-digest-check-sum-*")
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
	if err := os.Setenv("GOLEAN_SHA1_DIGEST_CHECK_SUM", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("crypto/sha1", "TestGoLeanSHA1DigestCheckSum", "difftest/crypto/sha1/digest-check-sum/testdata/checksum_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
