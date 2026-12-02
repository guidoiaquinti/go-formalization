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
	Words    [5]uint32
	Scratch  [64]byte
	Buffered int
	Length   uint64
	Expected string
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
			var saved []string
			for i := range row.Scratch {
				row.Scratch[i] = byte(i*7 + buffered)
				fmt.Fprint(&wire, " ", row.Scratch[i])
				saved = append(saved, strconv.Itoa(int(row.Scratch[i])))
			}
			fmt.Fprintln(&wire)
			row.Expected = "1732584193,4023233417,2562383102,271733878,3285377520|0|0|" + strings.Join(saved, ",")
			rows = append(rows, row)
		}
	}
	for i, got := range check.LeanRows("godiff-sha1-digest-reset", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-sha1-digest-reset-*")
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
	if err := os.Setenv("GOLEAN_SHA1_DIGEST_RESET", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("crypto/sha1", "TestGoLeanSHA1DigestReset", "difftest/crypto/sha1/digest-reset/testdata/reset_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
