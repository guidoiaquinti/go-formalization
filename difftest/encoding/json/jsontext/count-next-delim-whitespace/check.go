package main

import (
	"bytes"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const trim = ",: \n\r\t"
	var wire bytes.Buffer
	var expected []string
	add := func(input string, want int) {
		wire.WriteByte('0')
		for _, b := range []byte(input) {
			fmt.Fprint(&wire, " ", b)
		}
		wire.WriteByte('\n')
		expected = append(expected, strconv.Itoa(want))
	}
	var visit func(string)
	visit = func(prefix string) {
		add(prefix, len(prefix))
		for b := range 256 {
			count := len(prefix)
			if strings.ContainsRune(trim, rune(b)) {
				count++
			}
			add(prefix+string([]byte{byte(b)})+"x", count)
		}
		if len(prefix) < 2 {
			for _, b := range trim {
				visit(prefix + string(b))
			}
		}
	}
	visit("")
	for i, got := range check.LeanRows("godiff-jsontext-count-next-delim-whitespace", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, expected %q", i, got, expected[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanCountNextDelimWhitespace", "difftest/encoding/json/jsontext/count-next-delim-whitespace/testdata/count_test.go"); err != nil {
		log.Fatal(err)
	}
}
