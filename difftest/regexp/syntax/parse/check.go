package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/regexpfixture"
)

type fixture struct {
	Flags, Prior      int
	Text, Class, Want string
}

func main() {
	catalog, err := os.CreateTemp("", "golean-parse-catalog")
	must(err)
	defer os.Remove(catalog.Name())
	defer catalog.Close()
	_, err = regexpfixture.WriteRegistry(catalog)
	must(err)
	must(catalog.Close())

	examples := []string{"", "abc", "\x00", "\xff", "a☀é", "-", "a|", "|a", "a||b", "()", "(?:)",
		"(a|b)c", "(?P<abc>ab|abc)", "(?<x>)([a-])", "(?i:k)", "(?i)S(?-i:s)", "(?ms:.*^)", "(?:a){2,3}?",
		"^.$", "[ab]", "[-a]", "[a-]", "[a--b]", "[a-b-c]", "[z-a]", "[^a]", "[^^]", "[]a]",
		"[]", "[^]", "[", "[a", "[[", "[[:word:]]", "[[:^digit:]é]", "[[:bad:]]",
		`[\s\d\w\P{ascii}]`, `[\p{Han}\p{^ASCII}]`, `[\p{Lu}\p{Ll}]`, `\p{Assigned}`, `\pL`, `\p{`, `\P{}`,
		`a\Q[^$]b\E?`, `\Q[\w`, `\A\b\B\z`, `\C`, `\x{10ffff}\377\a`, `\x{110000}`, `\x`, `\`,
		"*", "(*)", "a**", "a++?", "a{0}", "a{001}", "a{4,2}", "a{1001}", "a{1000}", "a{1,}", "a{99999999999}",
		"(a", "a)", "(?i-)", "(?<no-good>abc)", "(a|b(?:cd|ce)*f)", "a\n\xff",
	}
	var cases []fixture
	for a := range 256 {
		for b := range 256 {
			raw := string([]byte{byte(a), byte(b)})
			cases = append(cases, fixture{Flags: (a + b) % 256, Prior: (a + b) % 2, Text: raw, Class: raw})
		}
	}
	for _, example := range examples {
		for _, flag := range []int{0, 1, 2, 3, 4, 8, 16, 32, 64, 128, 212, 213, 221, 255, 1023} {
			for prior := range 2 {
				cases = append(cases, fixture{Flags: flag, Prior: prior, Text: example, Class: strings.TrimPrefix(example, "[")})
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		var generate func(int) string
		generate = func(depth int) string {
			raw := []string{"a", "b", "ab", "λ", "[A-Z]", "[^a]", "[[:digit:]]", `\w`, `\x{00f6}`, `\p{Greek}`, ".", "^", "$", "(?:)", "()"}[random.Intn(15)]
			if depth == 0 {
				return raw
			}
			switch random.Intn(6) {
			case 0:
				return "(" + generate(depth-1) + "|" + generate(depth-1) + ")"
			case 1:
				return "(?i:" + generate(depth-1) + ")"
			case 2:
				return "(" + generate(depth-1) + "){2,3}?"
			case 3:
				return generate(depth-1) + generate(depth-1)
			default:
				return raw
			}
		}
		for i := range 20_000 {
			raw := make([]byte, random.Intn(33))
			_, err := random.Read(raw)
			must(err)
			s := string(raw)
			switch i % 6 {
			case 0:
				s = generate(2)
			case 1:
				s = examples[random.Intn(len(examples))] + s
			case 2:
				const alphabet = "ab[](){},?*+012\n\\"
				for j := range raw {
					raw[j] = alphabet[random.Intn(len(alphabet))]
				}
				s = string(raw)
			}
			rawClass := s
			if i%4 == 0 {
				rawClass = examples[random.Intn(len(examples))]
			}
			cases = append(cases, fixture{Flags: random.Intn(1024), Prior: random.Intn(2), Text: s, Class: strings.TrimPrefix(rawClass, "[")})
		}
	}
	file, err := os.CreateTemp("", "golean-regexp-parse")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for start := 0; start < len(cases); start += 1400 {
		block := cases[start:min(start+1400, len(cases))]
		var input bytes.Buffer
		for _, c := range block {
			fmt.Fprintf(&input, "%d %d %d", c.Flags, c.Prior, len(c.Text))
			raw := c.Text + c.Class
			for i := range len(raw) {
				fmt.Fprintf(&input, " %d", raw[i])
			}
			input.WriteByte('\n')
		}
		for i, lean := range check.LeanRows("godiff-regexp-parse", len(block), &input, catalog.Name()) {
			c := block[i]
			c.Want = lean
			must(encoder.Encode(c))
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_PARSE", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanRegexpParse",
		"difftest/regexp/syntax/parse/testdata/parse_test.go",
		"difftest/regexp/syntax/parser-composite/testdata/parser_composite_test.go"))
	fmt.Printf("%d regexp parse cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
