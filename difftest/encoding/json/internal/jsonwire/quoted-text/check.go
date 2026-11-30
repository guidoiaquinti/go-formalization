package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Byte                  byte
	Word                  uint16
	Rune                  rune
	Flags                 int
	Dst, Hex, Input, Want string
}

func wire(s string) string {
	fields := make([]string, len(s))
	for i := range len(s) {
		fields[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(fields, ",")
}

var hex4 = regexp.MustCompile("^[0-9A-Fa-f]{4}$")

const alphabet = "0123456789ABCDEFabcdef"

var shortEscape = map[byte]string{
	34: "\\\"", 92: "\\\\", 8: "\\b", 12: "\\f", 10: "\\n", 13: "\\r", 9: "\\t",
}

func prefix(input string, lower bool) bool {
	positions := []string{"\\", "u", alphabet, alphabet, alphabet, alphabet}
	if lower {
		positions[2], positions[3] = "Dd", "CDEFcdef"
	}
	for j := 0; j < min(6, len(input)); j++ {
		if !strings.ContainsRune(positions[j], rune(input[j])) {
			return false
		}
	}
	return true
}

func escapeASCII(b byte) string {
	if spelling, ok := shortEscape[b]; ok {
		return spelling
	}
	return fmt.Sprintf("\\u%04x", b)
}

func escapedRune(r rune) string {
	units := []uint16{uint16(r)}
	if r > 0xffff && r <= utf8.MaxRune {
		units = utf16.Encode([]rune{r})
	}
	var s strings.Builder
	for _, word := range units {
		fmt.Fprintf(&s, "\\u%04x", word)
	}
	return s.String()
}

func quote(dst, src string, flags int) (string, bool) {
	var s strings.Builder
	s.WriteString(dst)
	s.WriteByte('"')
	valid := utf8.ValidString(src)
	for _, r := range src {
		switch {
		case r <= 31 || r == '"' || r == '\\' || flags&1 != 0 && (r == '<' || r == '>' || r == '&'):
			s.WriteString(escapeASCII(byte(r)))
		case flags&2 != 0 && (r == 0x2028 || r == 0x2029):
			s.WriteString(escapedRune(r))
		default:
			s.WriteRune(r)
		}
	}
	s.WriteByte('"')
	return s.String(), !valid && flags&4 == 0
}

func expected(r fixture) string {
	out := "-"
	if hex4.MatchString(r.Hex) {
		number, err := strconv.ParseUint(r.Hex, 16, 16)
		must(err)
		out = strconv.FormatUint(number, 10)
	}
	a, err := quote(r.Dst, r.Input, r.Flags)
	b, publicErr := quote(r.Dst, r.Input, 0)
	return strings.Join([]string{out, strconv.FormatBool(prefix(r.Hex, false)), strconv.FormatBool(prefix(r.Hex, true)),
		wire(r.Dst + fmt.Sprintf("\\u%04x", r.Word)), wire(r.Dst + escapeASCII(r.Byte)), wire(r.Dst + escapedRune(r.Rune)),
		fmt.Sprintf("%t:%s", err, wire(a)), fmt.Sprintf("%t:%s", publicErr, wire(b))}, "|")
}

func main() {
	var rows []fixture
	for x := range 65536 {
		hex := fmt.Sprintf("%04x", x)
		if x%2 == 0 {
			hex = strings.ToUpper(hex)
		}
		rows = append(rows, fixture{Byte: byte(x), Word: uint16(x), Rune: rune(x), Flags: x % 8, Hex: hex, Dst: "x",
			Input: string([]byte{byte(x), byte(x >> 8)})})
	}
	for _, p := range []string{"", "\\", "\\u", "\\uD", "\\uDC", "\\uDC0", "\\uDC00", "\\uDC00extra", "\\uD800"} {
		for b := range 256 {
			rows = append(rows, fixture{Byte: byte(b), Word: 0xffff, Rune: 0x10000 + rune(b), Flags: b % 8, Hex: p + string([]byte{byte(b)}),
				Input: "<&>\u2028\u2029\ufffd"})
		}
	}
	for _, r := range []rune{-1 << 31, -1, 0, 0x7f, 0x80, 0xd7ff, 0xd800, 0xdfff, 0xe000, 0xfffd, 0xffff, 0x10000, 0x10ffff, 0x110000, 1<<31 - 1} {
		for flag := range 8 {
			for _, src := range []string{"", "\x00\"\\/\x7f", "\x80\xff", "\xef\xbf\xbd", "\xe2\x80", "😀", "<&>\u2028\u2029"} {
				rows = append(rows, fixture{Rune: r, Word: uint16(r), Byte: byte(r), Flags: flag, Input: src, Dst: "\x00"})
			}
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			data := make([]byte, random.Intn(31))
			_, err := random.Read(data)
			must(err)
			word := uint16(random.Uint32())
			hex := fmt.Sprintf("\\u%04x", word)
			hex = hex[:random.Intn(len(hex)+1)]
			if i%3 == 0 {
				hex = string(data[:min(7, len(data))])
			}
			cut := len(data) / 3
			rows = append(rows, fixture{Byte: byte(word), Word: word, Rune: rune(random.Uint32()), Flags: random.Intn(8), Dst: string(data[:cut]), Hex: hex,
				Input: string(data[cut:])})
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d", r.Byte, r.Word, r.Rune, r.Flags&1, r.Flags&2, r.Flags&4, len(r.Dst), len(r.Hex))
		raw := r.Dst + r.Hex + r.Input
		for i := range len(raw) {
			fmt.Fprint(&input, " ", raw[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-jsonwire-quoted-text")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-jsonwire-quoted-text", len(rows), &input) {
		row := rows[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(enc.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_JSON_QUOTED_TEXT", file.Name()))
	must(check.TestInPackage("encoding/json/internal/jsonwire", "TestGoLeanQuotedText",
		"difftest/encoding/json/internal/jsonwire/quoted-text/testdata/export_test.go",
		"difftest/encoding/json/internal/jsonwire/quoted-text/testdata/quoted_text_test.go"))
	fmt.Printf("%d JSON quoted text cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
