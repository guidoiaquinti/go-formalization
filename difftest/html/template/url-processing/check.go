package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Input, Builder string
	Norm, Trusted  bool
	NilBuilder     bool
	Want           string
}

func safe(input string) bool {
	proto, _, found := strings.Cut(input, ":")
	if !found || strings.Contains(proto, "/") {
		return true
	}
	for _, allowed := range []string{"http", "https", "mailto"} {
		if strings.EqualFold(allowed, proto) {
			return true
		}
	}
	return false
}

func escape(input string, normal bool) string {
	const always = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~"
	const also = "!#$&*+,/:;=?@[]"
	const hex = "0123456789abcdefABCDEF"
	var output strings.Builder
	for i := range len(input) {
		byte := input[i]
		isEscape := byte == '%' && i+2 < len(input) && strings.IndexByte(hex, input[i+1]) >= 0 && strings.IndexByte(hex, input[i+2]) >= 0
		if strings.IndexByte(always, byte) >= 0 || normal && (strings.IndexByte(also, byte) >= 0 || isEscape) {
			output.WriteByte(byte)
		} else {
			fmt.Fprintf(&output, "%%%02x", byte)
		}
	}
	return output.String()
}

func expected(c fixture) string {
	filtered := c.Input
	if !c.Trusted && !safe(c.Input) {
		filtered = "#ZgotmplZ"
	}
	result := "panic x"
	if !c.NilBuilder {
		escaped := escape(c.Input, c.Norm)
		result = fmt.Sprintf("%t x%x", escaped != c.Input, c.Builder+escaped)
	}
	return fmt.Sprintf("%t x%x x%x x%x x%x %s", safe(c.Input), filtered, escape(c.Input, c.Trusted),
		escape(c.Input, true), escape(c.Input, c.Trusted || c.Norm), result)
}

func asBit(value bool) int {
	if value {
		return 1
	}
	return 0
}

func validateFoldAliases() {
	aliases := map[rune]rune{0x017f: 's', 0x212a: 'k'}
	for r := rune(128); r <= unicode.MaxRune; r++ {
		for probe := unicode.SimpleFold(r); probe != r; probe = unicode.SimpleFold(probe) {
			if 'a' <= probe && probe <= 'z' && aliases[r] != probe {
				log.Fatalf("unexpected Unicode folding orbit %U to %U", r, probe)
			}
		}
	}
	for r, a := range aliases {
		if !strings.EqualFold(string(r), string(a)) {
			log.Fatalf("missing Unicode folding orbit %U to %U", r, a)
		}
	}
}

func main() {
	validateFoldAliases()
	var cases []fixture
	for a := range 256 {
		for _, raw := range []string{string([]byte{byte(a)}), "%" + string([]byte{byte(a), 'F'}), "%0" + string([]byte{byte(a)})} {
			for flags := range 4 {
				cases = append(cases, fixture{Input: raw, Builder: "prefix\xff", Norm: flags&1 != 0, Trusted: flags&2 != 0})
			}
		}
	}
	for _, raw := range []string{"", ":x", "./name:x", "HTTPS://example.test/a b", "httpſ://example.test", "mailto:a@example.test",
		"ftp://example.test", "urn:example:item", "path/part?a=1&b=2", "%AF%ca%A%GG", "%00", "é\ufffd", "\"'()[]{}\x00"} {
		for flags := range 8 {
			cases = append(cases, fixture{Input: raw, Builder: "prefix", Norm: flags&1 != 0,
				Trusted: flags&2 != 0, NilBuilder: flags&4 != 0})
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			raw := make([]byte, random.Intn(25))
			builder := make([]byte, random.Intn(9))
			random.Read(raw)
			random.Read(builder)
			body := string(raw)
			if i%3 == 0 {
				body = []string{"HTTPS", "ftp", "mailto", "https", "path/part", "tel"}[random.Intn(6)] + ":" + body
			}
			cases = append(cases, fixture{Input: body, Builder: string(builder),
				Norm: i%2 == 0, Trusted: i%4 < 2, NilBuilder: i%9 == 0})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, asBit(c.Trusted), " ", asBit(c.Norm), " ", asBit(c.NilBuilder), " ", len(c.Input))
		for _, field := range []string{c.Input, c.Builder} {
			for i := range len(field) {
				fmt.Fprint(&input, " ", field[i])
			}
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-url-processing")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-html-template-url-processing", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if lean != c.Want {
			log.Fatalf("case %+v: Lean got %q", c, lean)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_HTML_URL_PROCESSING", file.Name()))
	must(check.TestInPackage("html/template", "TestGoLeanURLProcessing",
		"difftest/html/template/url-processing/testdata/url_processing_test.go"))
	fmt.Printf("%d URL cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
