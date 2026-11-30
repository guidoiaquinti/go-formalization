package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var cssHex = regexp.MustCompile(`^[[:xdigit:]]{1,6}`)
var cssSpace = regexp.MustCompile(`^(?:\r\n|[\t\n\f\r ])`)
var nameASCII = regexp.MustCompile(`^[A-Za-z0-9_-]$`)

type fixture struct {
	Input, Keyword, Hex string
	Rune                rune
	Byte                byte
	Want                string
}

func nameChar(r rune) bool {
	if r < 128 {
		return nameASCII.MatchString(string(r))
	}
	return utf8.ValidRune(r) && r != 0xfffe && r != 0xffff
}

func endsKeyword(input, keyword string) bool {
	index := len(input) - len(keyword)
	if index < 0 || strings.ToLower(input[index:]) != keyword {
		return false
	}
	if index == 0 {
		return true
	}
	left, _ := utf8.DecodeLastRuneInString(input[:index])
	return !nameChar(left)
}

func decode(input string) string {
	var output strings.Builder
	for {
		literal, rest, found := strings.Cut(input, "\\")
		output.WriteString(literal)
		if !found || rest == "" {
			return output.String()
		}
		if digits := cssHex.FindString(rest); digits != "" {
			word, _ := strconv.ParseUint(digits, 16, 32)
			if word > unicode.MaxRune {
				digits = digits[:len(digits)-1]
				word >>= 4
			}
			output.WriteRune(rune(word))
			input = rest[len(digits):]
			input = input[len(cssSpace.FindString(input)):]
		} else {
			_, width := utf8.DecodeRuneInString(rest)
			output.WriteString(rest[:width])
			input = rest[width:]
		}
	}
}

func expected(c fixture) string {
	numeric := "0"
	if c.Hex != "" {
		if valid := cssHex.FindString(c.Hex); valid == "" {
			numeric = "panic"
		} else {
			// Chunk the valid text so arbitrarily long input retains low 32 bits.
			var word uint32
			for at := 0; at < len(c.Hex); at += 1 {
				nibble, err := strconv.ParseUint(c.Hex[at:at+1], 16, 8)
				if err != nil {
					numeric = "panic"
					break
				}
				word = word*16 + uint32(nibble)
			}
			if numeric != "panic" {
				numeric = strconv.FormatInt(int64(int32(word)), 10)
			}
		}
	}
	return fmt.Sprintf("%t %t x%x %t %t %s x%x %t",
		endsKeyword(c.Input, c.Keyword), nameChar(c.Rune), decode(c.Input), !strings.Contains(c.Input, "\\"),
		cssHex.MatchString(string([]byte{c.Byte})), numeric, c.Input[len(cssSpace.FindString(c.Input)):],
		cssSpace.MatchString(string([]byte{c.Byte})))
}

func main() {
	var cases []fixture
	for b := range 256 {
		for _, input := range []string{
			string([]byte{byte(b)}) + "URL", "\\" + string([]byte{byte(b)}), string([]byte{byte(b)}) + "x",
		} {
			cases = append(cases, fixture{Input: input, Keyword: "url", Hex: string([]byte{byte(b)}), Rune: rune(b), Byte: byte(b)})
		}
	}
	for _, r := range []rune{math.MinInt32, -1, 0, 127, 128, 0xd7ff, 0xd800, 0xdfff, 0xe000, 0xfffd, 0xfffe, 0xffff, 0x10000, 0x10ffff, 0x110000, math.MaxInt32} {
		for _, input := range []string{"", "\\", "\\0", "\\A B", "\\D800!", "\\10FFFF", "\\FFFFFFx", "\\110000\r\nZ",
			"\r\ntext", "\r\rtext", "\x0b url", "!URL", "İurl", "xurl", "äURL", "\xffURL", "\\\xff", "\\00a0\tZ"} {
			for _, hex := range []string{"", "00", "7f", "FFFFFFFF", "100000000", "1234567890ABCDEF", "2z"} {
				cases = append(cases, fixture{Input: input, Keyword: "url", Hex: hex, Rune: r, Byte: byte(r)})
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			raw := make([]byte, random.Intn(13))
			random.Read(raw)
			text := string(raw)
			if i%2 == 0 {
				text += fmt.Sprintf("\\%X", random.Uint32()&0xffffff) + []string{"\r\n", " ", "!", ""}[i%4]
			}
			if i%3 == 0 {
				text += "URL"
			}
			hex := strconv.FormatUint(random.Uint64(), 16)
			if i%4 == 0 {
				hex += string(raw)
			}
			cases = append(cases, fixture{Input: text, Keyword: []string{"", "url", "important", "x"}[i%4], Hex: hex,
				Rune: rune(random.Uint32()), Byte: byte(random.Uint32())})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, c.Rune, " ", c.Byte, " ", len(c.Input), " ", len(c.Keyword))
		for _, text := range []string{c.Input, c.Keyword, c.Hex} {
			for i := range len(text) {
				fmt.Fprint(&input, " ", text[i])
			}
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-css-lexical")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-html-template-css-lexical", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if lean != c.Want {
			log.Fatalf("case %+v: Lean got %q", c, lean)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_HTML_CSS_LEXICAL", file.Name()))
	must(check.TestInPackage("html/template", "TestGoLeanCSSLexical",
		"difftest/html/template/css-lexical/testdata/css_lexical_test.go"))
	fmt.Printf("%d CSS cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
