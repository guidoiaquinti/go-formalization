package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Flags                   uint64
	Cut, Options            int
	Strict                  bool
	Dst, Alias, Input, Want string
}

type result struct {
	n              int
	flags          uint64
	issue, decoded string
}

func wire(s string) string {
	fields := make([]string, len(s))
	for i := range len(s) {
		fields[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(fields, ",")
}

func message(label, what, where string) string {
	shown := "\"" + what + "\""
	if utf8.RuneCountInString(what) == 1 {
		r, n := utf8.DecodeRuneInString(what)
		if n == 1 && r == utf8.RuneError {
			shown = fmt.Sprintf("'\\x%02x'", what[0])
		} else {
			shown = strconv.QuoteRune(r)
		}
	} else if strings.ContainsFunc(what, func(r rune) bool {
		return r == 96 || r == utf8.RuneError || unicode.IsSpace(r) || !unicode.IsPrint(r)
	}) {
		shown = strconv.Quote(what)
	} else {
		shown = string(rune(96)) + what + string(rune(96))
	}
	return "syntax:" + wire("invalid "+label+" "+shown+" "+where)
}

func badChar(input, where string) string {
	_, n := utf8.DecodeRuneInString(input)
	return message("character", input[:n], where)
}

func badEscape(input string) string {
	label := "escape sequence"
	if len(input) > 6 {
		label = "surrogate pair"
	}
	return message(label, input, "in string")
}

var fullHex = regexp.MustCompile("^\\\\u[0-9a-fA-F]{4}")
var hexPart = regexp.MustCompile("^\\\\(?:u[0-9a-fA-F]{0,4})?$")
var lowPart = regexp.MustCompile("^\\\\(?:u(?:[dD](?:[c-fC-F][0-9a-fA-F]{0,2})?)?)?$")
var simple = map[byte]byte{34: 34, 92: 92, 47: 47, 'b': 8, 'f': 12, 'n': 10, 'r': 13, 't': 9}

func scan(s string, start int, flags uint64, strict, decoding bool) result {
	var decoded strings.Builder
	current := "ok"
	output := func(n int, status string) result { return result{n, flags, status, decoded.String()} }
	if start == 0 {
		if s == "" {
			return output(0, "eof")
		}
		if s[0] != '"' {
			return output(0, badChar(s, "at start of string (expecting '\"')"))
		}
		start = 1
	}
	for i := start; i < len(s); {
		if s[i] == '"' {
			if decoding && i+1 < len(s) {
				return output(i+1, badChar(s[i+1:], "after string value"))
			}
			return output(i+1, current)
		}
		if s[i] != '\\' {
			r, n := utf8.DecodeRuneInString(s[i:])
			switch {
			case r < 32:
				flags |= 3
				return output(i, badChar(s[i:], "in string (expecting non-control character)"))
			case r == utf8.RuneError && n == 1:
				if !utf8.FullRuneInString(s[i:]) {
					return output(i, "eof")
				}
				flags |= 3
				if strict {
					return output(i, "utf8")
				}
				if decoding {
					current = "utf8"
					decoded.WriteRune(utf8.RuneError)
				}
			default:
				decoded.WriteString(s[i : i+n])
			}
			i += n
			continue
		}
		escape := s[i:]
		flags |= 1
		if len(escape) == 1 {
			return output(i, "eof")
		}
		if value, ok := simple[escape[1]]; ok {
			if value == '/' {
				flags |= 2
			}
			decoded.WriteByte(value)
			i += 2
			continue
		}
		if escape[1] != 'u' {
			flags |= 2
			return output(i, badEscape(escape[:2]))
		}
		unicodeEscape := fullHex.FindString(escape)
		if unicodeEscape == "" {
			if len(escape) < 6 && hexPart.MatchString(escape) {
				return output(i, "eof")
			}
			flags |= 2
			return output(i, badEscape(escape[:min(6, len(escape))]))
		}
		value, err := strconv.ParseUint(unicodeEscape[2:], 16, 16)
		must(err)
		r := rune(value)
		if r >= 32 || strings.ContainsRune("\b\f\n\r\t", r) || strings.ContainsAny(unicodeEscape, "ABCDEF") {
			flags |= 2
		}
		if utf16.IsSurrogate(r) && (strict || decoding) {
			tail := escape[6:]
			next := fullHex.FindString(tail)
			if next != "" {
				second, err := strconv.ParseUint(next[2:], 16, 16)
				must(err)
				if combined := utf16.DecodeRune(r, rune(second)); combined != utf8.RuneError {
					decoded.WriteRune(combined)
					i += 12
					continue
				}
			}
			if len(tail) < 6 && (tail == "" || lowPart.MatchString(tail)) {
				if decoding {
					decoded.WriteRune(utf8.RuneError)
				}
				return output(i, "eof")
			}
			current = badEscape(escape[:min(12, len(escape))])
			if strict {
				return output(i, current)
			}
		}
		decoded.WriteRune(r)
		i += 6
	}
	return output(len(s), "eof")
}

func quote(s string, flags int, preserve bool) string {
	var b strings.Builder
	if !preserve {
		b.WriteByte('"')
	}
	short := map[rune]string{34: "\\\"", 92: "\\\\", 8: "\\b", 12: "\\f", 10: "\\n", 13: "\\r", 9: "\\t"}
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		verbatim := s[i : i+n]
		switch {
		case flags&1 != 0 && (r == '<' || r == '>' || r == '&'),
			flags&2 != 0 && (r == 0x2028 || r == 0x2029):
			fmt.Fprintf(&b, "\\u%04x", r)
		case preserve:
			b.WriteString(verbatim)
		default:
			if named, ok := short[r]; ok {
				b.WriteString(named)
			} else if r < 32 {
				fmt.Fprintf(&b, "\\u%04x", r)
			} else {
				b.WriteRune(r)
			}
		}
		i += n
	}
	if !preserve {
		b.WriteByte('"')
	}
	return b.String()
}

func expected(r fixture) string {
	show := func(v result) string { return fmt.Sprintf("%d,%d,%s", v.n, v.flags, v.issue) }
	full := scan(r.Input, 0, r.Flags, r.Strict, false)
	cut := scan(r.Input[:r.Cut], 0, r.Flags, r.Strict, false)
	resume := "-"
	if cut.issue == "eof" {
		resume = show(scan(r.Input, cut.n, cut.flags, r.Strict, false))
	}
	decoded := scan(r.Input, 0, 0, false, true)
	unq := wire(r.Dst + decoded.decoded)
	if decoded.issue == "ok" {
		var original string
		if err := json.Unmarshal([]byte(r.Input), &original); err != nil || original != decoded.decoded {
			log.Fatalf("unquote oracle disagrees with JSON grammar on %q: %q %v vs %q", r.Input, original, err, decoded.decoded)
		}
	}
	public := decoded.issue
	if public != "ok" {
		public = "wrapped:" + public
	}
	raw := r.Alias[1 : len(r.Alias)-1]
	reformat := scan(r.Input, 0, 0, r.Options&4 == 0, false)
	reformatted := r.Dst
	if reformat.issue == "ok" {
		source := r.Input[:reformat.n]
		options := r.Options
		switch {
		case options&3 == 0 && (reformat.flags&2 == 0 || options&8 != 0):
			reformatted += source
		case options&8 != 0:
			reformatted += quote(source, options, true)
		default:
			reformatted += quote(scan(source, 0, 0, false, true).decoded, options, false)
		}
	}
	return strings.Join([]string{show(full), show(cut), resume, unq + ":" + decoded.issue, unq + ":" + public, "true:" + wire(raw), "false:" + wire(raw),
		fmt.Sprintf("%s:%d:%s", wire(reformatted), reformat.n, reformat.issue)}, "|")
}

func main() {
	var rows []fixture
	for a := range 256 {
		for b := range 256 {
			input := "\"" + string([]byte{byte(a), byte(b)}) + "\""
			rows = append(rows, fixture{Flags: uint64(a & 7), Cut: (a + b) % 5, Options: (a + b) % 16, Strict: (a+b)%2 == 0, Input: input, Alias: "\"abc\""})
		}
	}
	forms := []string{"", "x", "\"", "\"x", "\"\"", "\"x\"y", "\"<>&\u2028\u2029\"", "\"\\", "\"\\/\"",
		"\"\\u0\"", "\"\\ua", "\"\\u0000\"", "\"\\u001f\"", "\"\\u001F\"", "\"\\u0008\"", "\"\\u002f\"",
		"\"\\uD800\"", "\"\\uDC00\"", "\"\\uD800", "\"\\uDEAD\\uDC", "\"\\uDEAD\\udb",
		"\"\\ud800\\udc00\"", "\"\\uDC00\\uDC00\"", "\"\\uD800\\uD800\"", "\"\\uD800\\uDEAD\"x",
		"\"\xff\\uD800x\"", "\"\\uD800x\xff\"", "\"\xc2", "\"\xe0\x80", "\"\xf0\x9f", "\"\xff", "\"\ufeff\"", "\"\ufffd\""}
	for _, s := range forms {
		for cut := 0; cut <= len(s); cut++ {
			for option := range 16 {
				for _, strict := range []bool{false, true} {
					rows = append(rows, fixture{Flags: 1<<63 | 8, Cut: cut, Options: option, Strict: strict, Input: s, Dst: "dst", Alias: "\"\""})
				}
			}
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			raw := make([]byte, random.Intn(30))
			_, err := random.Read(raw)
			must(err)
			s := string(raw)
			switch i % 6 {
			case 0:
				s = "\"" + s
			case 1:
				s = "\"" + s + "\""
			case 2:
				s = "\"" + fmt.Sprintf("\\u%04x", uint16(random.Uint32())) + s + "\""
			case 3:
				s = "\"" + strings.TrimPrefix(quote(s, 0, false), "\"")
			case 4:
				s = forms[random.Intn(len(forms))] + s
			}
			aliases := []string{"\"\"", "\"hello\"", "\"界é\"", "\"<>/\""}
			rows = append(rows, fixture{Flags: random.Uint64(), Cut: random.Intn(len(s) + 1), Options: random.Intn(16), Strict: i%2 == 0,
				Dst: s[:min(3, len(s))], Alias: aliases[random.Intn(len(aliases))], Input: s})
		}
	}
	if strconv.IntSize == 32 {
		for i := range rows {
			rows[i].Flags &= 1<<32 - 1
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		strict := 0
		if r.Strict {
			strict = 1
		}
		fmt.Fprintf(&input, "%d %d %d %d %d %d", r.Flags, r.Cut, strict, r.Options, len(r.Dst), len(r.Alias))
		for _, s := range []string{r.Dst, r.Alias, r.Input} {
			for i := range len(s) {
				fmt.Fprint(&input, " ", s[i])
			}
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-jsonwire-string-read")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-jsonwire-string-read", len(rows), &input) {
		r := rows[i]
		r.Want = expected(r)
		if lean != r.Want {
			log.Fatalf("row %d %+v: Lean %q", i, r, lean)
		}
		must(enc.Encode(r))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_JSON_STRING_READ", file.Name()))
	must(check.TestInPackage("encoding/json/internal/jsonwire", "TestGoLeanStringRead",
		"difftest/encoding/json/internal/jsonwire/string-read/testdata/string_read_test.go"))
	fmt.Printf("%d JSON string-reading cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
