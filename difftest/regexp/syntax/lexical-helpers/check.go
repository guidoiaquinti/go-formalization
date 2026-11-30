package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Rune      rune
	Raw, Want string
}

func main() {
	f, err := os.CreateTemp("", "golean-regexp-lexical")
	must(err)
	defer os.Remove(f.Name())
	defer f.Close()
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprint(&input, c.Rune)
			for i := range len(c.Raw) {
				fmt.Fprint(&input, " ", c.Raw[i])
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-regexp-lexical-helpers", len(cases), &input) {
			c := cases[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean observations\n", label, len(cases))
	}
	edges := []string{"", "0", "00", "01", "42", "09tail", "1tail", "-1", "999999999", "1000000000", "9999999990tail",
		"{}", "{1}", "{1,}", "{1,2}tail", "{1", "{1,", "{1,", "{1,x}", "{1,02}", "{0}", "{01}", "{1x}",
		"{9999999999,2}", "{1,9999999999}tail", "{1,9999999999x", "a_1", "9_z", "ä", "\xef\xbf\xbd", "abc\xff", "\xe2\x82", "β\x80!"}
	var fixed []fixture
	for _, r := range []rune{math.MinInt32, -1, 0, '0', '9', 'A', 'F', 'G', 'Z', '_', 'a', 'f', 'g', 'z', 127, 128, 0x10ffff, math.MaxInt32} {
		for _, raw := range edges {
			fixed = append(fixed, fixture{Rune: r, Raw: raw})
		}
	}
	compare("focused boundaries", fixed)
	var exhaustive []fixture
	for a := range 256 {
		exhaustive = append(exhaustive, fixture{Rune: rune(a), Raw: string([]byte{byte(a)})})
		for b := range 256 {
			exhaustive = append(exhaustive, fixture{Rune: rune(b), Raw: string([]byte{byte(a), byte(b)})})
		}
		if a%16 == 15 {
			compare("one/two-byte block", exhaustive)
			exhaustive = exhaustive[:0]
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			cases := make([]fixture, 5000)
			for i := range cases {
				raw := make([]byte, r.Intn(33))
				_, err := r.Read(raw)
				must(err)
				text := string(raw)
				switch i % 5 {
				case 0:
					text = fmt.Sprintf("{%d,%d}%s", r.Uint32(), r.Uint32(), text)
				case 1:
					text = fmt.Sprintf("{%d,}%s", r.Intn(10000), text)
				case 2:
					text = fmt.Sprintf("%d%s", r.Uint64(), text)
				case 3:
					text = edges[r.Intn(len(edges))] + text
				}
				scalar := rune(r.Uint32())
				if i%2 == 0 {
					scalar = rune(r.Intn(128))
				}
				cases[i] = fixture{Rune: scalar, Raw: text}
			}
			compare(fmt.Sprintf("seed %d block %d", seed, block), cases)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_REGEXP_LEXICAL_HELPERS_ROWS", f.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanLexicalHelpers", "difftest/regexp/syntax/lexical-helpers/testdata/helpers_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
