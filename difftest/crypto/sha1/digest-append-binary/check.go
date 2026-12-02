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
	Words            [5]uint32
	Scratch          [64]byte
	Buffered         int
	Length           uint64
	Prefix, Expected []byte
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for _, fullBlocks := range []uint64{0, ^uint64(0) >> 6} {
		for buffered := range 64 {
			row := fixture{
				Words:    [5]uint32{0xffffffff, 0xaaaaaaaa, uint32(buffered), 0x01234567, 0xfedcba98},
				Buffered: buffered, Length: fullBlocks*64 + uint64(buffered),
			}
			fmt.Fprint(&wire, row.Buffered, " ", row.Length)
			for _, word := range row.Words {
				fmt.Fprint(&wire, " ", word)
			}
			prefixed := fullBlocks != 0
			if prefixed {
				row.Prefix = []byte{0xff, 0x70}
				fmt.Fprint(&wire, " 1")
			} else {
				fmt.Fprint(&wire, " 0")
			}
			for i := range row.Scratch {
				row.Scratch[i] = byte(i*7 + buffered)
				fmt.Fprint(&wire, " ", row.Scratch[i])
			}
			fmt.Fprintln(&wire)
			row.Expected = append(bytes.Clone(row.Prefix), 's', 'h', 'a', 1)
			for _, word := range row.Words {
				row.Expected = binary.BigEndian.AppendUint32(row.Expected, word)
			}
			row.Expected = append(row.Expected, row.Scratch[:buffered]...)
			row.Expected = append(row.Expected, make([]byte, 64-buffered)...)
			row.Expected = binary.BigEndian.AppendUint64(row.Expected, row.Length)
			rows = append(rows, row)
		}
	}
	for i, got := range check.LeanRows("godiff-sha1-digest-append-binary", len(rows), &wire) {
		var expected []string
		for _, octet := range rows[i].Expected {
			expected = append(expected, strconv.Itoa(int(octet)))
		}
		if want := strings.Join(expected, ","); got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-sha1-digest-append-binary-*")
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
	if err := os.Setenv("GOLEAN_SHA1_DIGEST_APPEND_BINARY", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("crypto/sha1", "TestGoLeanSHA1DigestAppendBinary", "difftest/crypto/sha1/digest-append-binary/testdata/append_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
