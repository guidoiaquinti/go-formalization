package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const defaultV1 = 0x5ffc0b80626

func main() {
	// These literal words follow the pinned jsonflags constants and are
	// independent of the native factory calls and Lean exponent formulas.
	off := []uint64{
		0x000040000000, 0x000080000000, 0x000100000000, 0x000200000000,
		0x000400000000, 0x000800000000, 0x001000000000, 0x002000000000,
		0x004000000000, 0x008000000000, 0x010000000000, 0x020000000000, 0x040000000000,
	}
	on := []uint64{
		0x000040000001, 0x000080000001, 0x000100000001, 0x000200000001,
		0x000400000001, 0x000800000001, 0x001000000001, 0x002000000001,
		0x004000000001, 0x008000000001, 0x010000000001, 0x020000000001, 0x040000000001,
	}
	want := []string{
		encode(append(off, defaultV1, defaultV1)),
		encode(append(on, defaultV1, defaultV1)),
	}
	if err := os.Setenv("GOLEAN_JSON_LEGACY_OPTIONS", strings.Join(want, "\n")); err != nil {
		log.Fatal(err)
	}
	if err := check.TestInPackage("encoding/json", "TestGoLeanLegacyOptions",
		"difftest/encoding/json/legacy-options/testdata/options_test.go"); err != nil {
		log.Fatal(err)
	}
	got := check.LeanRows("godiff-json-legacy-options", 2, strings.NewReader("0\n1\n"))
	rejected := 0
	for row := range got {
		if got[row] != want[row] {
			log.Fatalf("row %d: Lean %q, want %q", row, got[row], want[row])
		}
		words := strings.Split(got[row], ":")
		reject := func(column int, value uint64) {
			if words[column] == strconv.FormatUint(value, 10) {
				log.Fatalf("row %d column %d accepted altered word %#x", row, column, value)
			}
			rejected++
		}
		for column, offWord := range off {
			reject(column, (offWord>>1)|uint64(row))
			reject(column, offWord|uint64(1-row))
		}
		reject(13, defaultV1|(1<<41))
		reject(14, defaultV1&^(1<<42))
	}
	if rejected != 56 {
		log.Fatalf("tested %d altered words, want 56", rejected)
	}
	fmt.Printf("two exhaustive Boolean rows plus the default profile rejected %d altered words\n", rejected)
}

func encode(words []uint64) string {
	fields := make([]string, len(words))
	for i, word := range words {
		fields[i] = strconv.FormatUint(word, 10)
	}
	return strings.Join(fields, ":")
}
