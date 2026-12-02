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
	Input    []byte
	Words    [5]uint32
	Scratch  [64]byte
	Buffered int
	Length   uint64
	Status   string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	unchanged := fixture{Words: [5]uint32{1, 2, 3, 4, 5}, Buffered: 7, Length: 7}
	for i := range unchanged.Scratch {
		unchanged.Scratch[i] = 85
	}
	add := func(input []byte, expected fixture, status string) {
		expected.Input, expected.Status = input, status
		rows = append(rows, expected)
		fmt.Fprint(&wire, len(input))
		for _, octet := range input {
			fmt.Fprintf(&wire, " %d", octet)
		}
		fmt.Fprintln(&wire)
	}
	for _, base := range []uint64{0, ^uint64(0) - 63} {
		for buffered := range 64 {
			row := fixture{
				Words:    [5]uint32{0xffffffff, 0xaaaaaaaa, uint32(buffered), 0x01234567, 0xfedcba98},
				Buffered: buffered, Length: base + uint64(buffered),
			}
			input := []byte{'s', 'h', 'a', 1}
			for _, word := range row.Words {
				input = binary.BigEndian.AppendUint32(input, word)
			}
			for i := range row.Scratch {
				row.Scratch[i] = byte(i*7 + buffered)
			}
			input = append(input, row.Scratch[:]...)
			input = binary.BigEndian.AppendUint64(input, row.Length)
			badIdentifier := bytes.Clone(input)
			badIdentifier[3] = 2
			add(input, row, "ok")
			add(badIdentifier, unchanged, "identifier")
			add(input[:len(input)-1], unchanged, "size")
			add(append(bytes.Clone(input), 0), unchanged, "size")
		}
	}
	add([]byte{}, unchanged, "identifier")
	add([]byte{'s', 'h', 'a', 1}, unchanged, "size")
	for i, got := range check.LeanRows("godiff-sha1-digest-unmarshal-binary", len(rows), &wire) {
		row := rows[i]
		var scratch []string
		for _, octet := range row.Scratch {
			scratch = append(scratch, strconv.Itoa(int(octet)))
		}
		want := fmt.Sprintf("%s|%d,%d,%d,%d,%d|%d|%d|%s", row.Status, row.Words[0], row.Words[1],
			row.Words[2], row.Words[3], row.Words[4], row.Buffered, row.Length, strings.Join(scratch, ","))
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-sha1-digest-unmarshal-binary-*")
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
	if err := os.Setenv("GOLEAN_SHA1_DIGEST_UNMARSHAL_BINARY", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("crypto/sha1", "TestGoLeanSHA1DigestUnmarshalBinary", "difftest/crypto/sha1/digest-unmarshal-binary/testdata/unmarshal_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
