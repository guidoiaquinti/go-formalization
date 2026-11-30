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
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const jsSpace = "\f\n\r\t\v \u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff"

var names = strings.Split(";application/ecmascript;application/javascript;application/json;application/ld+json;application/x-ecmascript;application/x-javascript;module;text/ecmascript;text/javascript;text/javascript1.0;text/javascript1.1;text/javascript1.2;text/javascript1.3;text/javascript1.4;text/javascript1.5;text/jscript;text/livescript;text/x-ecmascript;text/x-javascript", ";")
var allowed = makeSet(names)
var keywords = strings.Fields("break case continue delete do else finally in instanceof return throw try typeof void")
var keyword = makeSet(keywords)
var identifier = regexp.MustCompile(`[A-Za-z0-9_$]+$`)
var part = regexp.MustCompile(`^[A-Za-z0-9_$]$`)

type fixture struct {
	Preceding byte
	Rune      rune
	Input     string
	Want      string
}

func makeSet(values []string) map[string]bool {
	result := make(map[string]bool, len(values))
	for _, value := range values {
		result[value] = true
	}
	return result
}

func context(input string, previous byte) byte {
	tokens := strings.TrimRight(input, jsSpace)
	if tokens == "" {
		return previous
	}
	last := tokens[len(tokens)-1]
	if last == '+' || last == '-' {
		suffix := len(tokens) - len(strings.TrimRight(tokens, string(last)))
		return byte(1 - suffix%2)
	}
	if last == '.' {
		if len(tokens) > 1 && strings.ContainsRune("0123456789", rune(tokens[len(tokens)-2])) {
			return 1
		}
		return 0
	}
	if strings.ContainsRune(",<>=*%&|^?!~([:;{}", rune(last)) || keyword[identifier.FindString(tokens)] {
		return 0
	}
	return 1
}

func expected(c fixture) string {
	name := fmt.Sprintf("jsCtx(%d)", c.Preceding)
	if c.Preceding < 3 {
		name = []string{"jsCtxRegexp", "jsCtxDivOp", "jsCtxUnknown"}[c.Preceding]
	}
	bare, _, _ := strings.Cut(c.Input, ";")
	return fmt.Sprintf("%d %t %t %s", context(c.Input, c.Preceding), part.MatchString(string(c.Rune)),
		allowed[strings.TrimSpace(strings.ToLower(bare))], name)
}

func main() {
	mapping := map[rune]rune{0x0130: 'i', 0x212a: 'k'}
	for r := rune(128); r <= unicode.MaxRune; r++ {
		lower := unicode.ToLower(r)
		expected, listed := mapping[r]
		if lower < 128 != listed || listed && lower != expected {
			log.Fatalf("unexpected Unicode-to-ASCII lowercase mapping %U to %U", r, lower)
		}
	}
	var cases []fixture
	for state := range 256 {
		for _, input := range []string{"", jsSpace, "\u0085", "42.", ".", "--", "---", "+", "++", "return", "x$return", "return_", "return\u2028", "x\xff", "}", "İ", "application/javascrİpt"} {
			cases = append(cases, fixture{Preceding: byte(state), Rune: rune(state), Input: input})
		}
	}
	for b := range 256 {
		for _, prior := range []byte{0, 1, 2, 255} {
			for _, text := range []string{string([]byte{byte(b)}), "return" + string([]byte{byte(b)}), string([]byte{byte(b), '.'})} {
				cases = append(cases, fixture{Preceding: prior, Rune: rune(b), Input: text})
			}
		}
	}
	for _, input := range append(append([]string{}, names...), keywords...) {
		for _, text := range []string{input, strings.ToUpper(input), "\u0085" + input + "\u3000; opt=1",
			strings.ReplaceAll(input, "i", "İ"), input + "\u2028", "x$" + input, input + "0"} {
			cases = append(cases, fixture{Preceding: 2, Rune: math.MinInt32, Input: text})
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			raw := make([]byte, random.Intn(17))
			random.Read(raw)
			input := string(raw)
			if i%3 == 0 {
				input += keywords[random.Intn(len(keywords))] + "\u2000"
			} else if i%3 == 1 {
				input = " " + names[random.Intn(len(names))] + ";" + input
			}
			cases = append(cases, fixture{Preceding: byte(random.Uint32()), Rune: rune(random.Uint32()), Input: input})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, c.Preceding, " ", c.Rune)
		for i := range len(c.Input) {
			fmt.Fprint(&input, " ", c.Input[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-html-js-context")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-html-template-js-context", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if lean != c.Want {
			log.Fatalf("input %q, rune %d, prior %d: Lean got %q, want %q", c.Input, c.Rune, c.Preceding, lean, c.Want)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_HTML_JS_CONTEXT", file.Name()))
	must(check.TestInPackage("html/template", "TestGoLeanJSContext",
		"difftest/html/template/js-context/testdata/js_context_test.go"))
	fmt.Printf("%d JavaScript classification cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
