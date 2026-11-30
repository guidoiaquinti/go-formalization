package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	A, B              string
	Rune, Size, Limit int
	Want              string
}

func octets(s string) string {
	fields := make([]string, len(s))
	for i, b := range []byte(s) {
		fields[i] = strconv.Itoa(int(b))
	}
	return strings.Join(fields, ",")
}

func receipt(order int, number string, pointer string, invalid bool) string {
	return fmt.Sprintf("%d|%s|%s|%t", order, number, octets(pointer), invalid)
}

func main() {
	const max = "18446744073709551615"
	rows := []struct {
		label string
		fixture
		wrong string
	}{
		{"astral precedes later BMP in UTF-16", fixture{"\U00010000", "\ue000", 0xfffd, 3, 3, receipt(-1, "0:false", "\ue000", false)}, receipt(1, "0:false", "\ue000", false)},
		{"malformed runes use byte tie breaker", fixture{"\x81", "\x80", 0xfffd, 1, 1, receipt(1, "0:false", "\x80", true)}, receipt(0, "0:false", "\x80", true)},
		{"literal replacement occupies three bytes", fixture{"\ufffd", "\xff", 0xfffd, 3, 1, receipt(-1, "0:false", "\xff", false)}, receipt(0, "0:false", "\xff", true)},
		{"maximum unsigned integer", fixture{max, "", 0, 0, 0, receipt(1, max+":true", "", false)}, receipt(1, max+":false", "", false)},
		{"saturates on unsigned overflow", fixture{"18446744073709551616", "", 0, 1, 0, receipt(1, max+":false", "", false)}, receipt(1, "0:false", "", false)},
		{"rejects leading zero", fixture{"01", "", 0, 1, 0, receipt(1, "0:false", "", false)}, receipt(1, "1:true", "", false)},
		{"slash-aligned pointer truncation", fixture{"", "/a/b/c", 0, 1, 4, receipt(-1, "0:false", "/a/…/c", false)}, receipt(-1, "0:false", "/a…/c", false)},
		{"removes both cut multibyte fragments", fixture{"", "éxé", 0, 1, 2, receipt(-1, "0:false", "…", false)}, receipt(-1, "0:false", "\xc3…\xa9", false)},
		{"zero budget uses ellipsis", fixture{"", "abc", 0, 0, 0, receipt(-1, "0:false", "…", false)}, receipt(-1, "0:false", "", false)},
		{"single zero is accepted", fixture{"0", "0", 0x1f600, 1, 1, receipt(0, "0:true", "0", false)}, receipt(0, "0:false", "0", true)},
	}
	file, err := os.CreateTemp("", "golean-jsonwire-parse-compare-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprint(&input, row.Rune, " ", row.Size, " ", row.Limit, " -2")
		for _, b := range []byte(row.A) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprint(&input, " -2")
		for _, b := range []byte(row.B) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_JSONWIRE_PARSE_COMPARE", file.Name()))
	must(check.TestInPackage("encoding/json/internal/jsonwire", "TestGoLeanJSONWireParseCompare",
		"difftest/encoding/json/internal/jsonwire/parse-compare/testdata/parse_compare_test.go"))
	for i, got := range check.LeanRows("godiff-jsonwire-parse-compare", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.Want || got == row.wrong {
			log.Fatalf("%s: Lean %q, want %q", row.label, got, row.Want)
		}
	}
	log.Printf("%d independent JSON wire cases rejected %d altered receipts", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
