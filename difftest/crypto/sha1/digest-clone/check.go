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
			row.Expected = fmt.Sprintf("%d,%d,%d,%d,%d|%d|%d|%s", row.Words[0], row.Words[1],
				row.Words[2], row.Words[3], row.Words[4], row.Buffered, row.Length, strings.Join(saved, ","))
			rows = append(rows, row)
		}
	}
	for i, got := range check.LeanRows("godiff-sha1-digest-clone", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-sha1-digest-clone-*")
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
	if err := os.Setenv("GOLEAN_SHA1_DIGEST_CLONE", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("crypto/sha1", "TestGoLeanSHA1DigestClone", "difftest/crypto/sha1/digest-clone/testdata/clone_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
