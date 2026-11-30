package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"github.com/guidoiaquinti/go-formalization/difftest/strconv/internal/quotecheck"
)

type fixture struct {
	Rune           rune
	Quote          byte
	ASCII, Graphic bool
	Prefix         []byte
	Want           [3]string
}

func encode(values []string) string {
	var row strings.Builder
	for i, value := range values {
		if i != 0 {
			row.WriteByte(' ')
		}
		fmt.Fprintf(&row, "x%x", value)
	}
	return row.String()
}

func main() {
	var cases []fixture
	for delimiter := range 256 {
		for flags := range 4 {
			for _, r := range []rune{
				math.MinInt32, -65376, -1, 0, '\a', '\b', '\f', '\n', '\r', '\t', '\v',
				31, ' ', rune(delimiter), '"', '\'', '\\', 126, 127, 128, 160, 173, 0x2000,
				0xd7ff, 0xd800, 0xdfff, 0xe000, 0xfffd, 0xffff, 0x10000, 0x10ffff, 0x110000, math.MaxInt32,
			} {
				cases = append(cases, fixture{Rune: r, Quote: byte(delimiter), ASCII: flags&1 != 0,
					Graphic: flags&2 != 0, Prefix: []byte{0, 255, 64}})
			}
		}
	}
	boundaries := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			r := rune(random.Uint32())
			if i%2 == 0 {
				r = rune(random.Intn(unicode.MaxRune + 1))
			}
			prefix := make([]byte, random.Intn(9))
			random.Read(prefix)
			cases = append(cases, fixture{Rune: r, Quote: byte(random.Uint32()),
				ASCII: random.Intn(2) == 0, Graphic: random.Intn(2) == 0, Prefix: prefix})
		}
	}

	var input bytes.Buffer
	for _, c := range cases {
		ascii, graphic := 0, 0
		if c.ASCII {
			ascii = 1
		}
		if c.Graphic {
			graphic = 1
		}
		fmt.Fprint(&input, c.Rune, " ", c.Quote, " ", ascii, " ", graphic)
		for _, value := range c.Prefix {
			fmt.Fprint(&input, " ", value)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-strconv-quote-rune")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-strconv-quote-rune", len(cases), &input) {
		c := cases[i]
		r, dst := c.Rune, c.Prefix
		basic, ascii, graphic := quotecheck.QuoteRune(r, '\'', false, false), quotecheck.QuoteRune(r, '\'', true, false), quotecheck.QuoteRune(r, '\'', false, true)
		wantPublic := []string{basic, ascii, graphic, string(dst) + basic, string(dst) + ascii, string(dst) + graphic}
		gotPublic := []string{
			strconv.QuoteRune(r), strconv.QuoteRuneToASCII(r), strconv.QuoteRuneToGraphic(r),
			string(strconv.AppendQuoteRune(bytes.Clone(dst), r)),
			string(strconv.AppendQuoteRuneToASCII(bytes.Clone(dst), r)),
			string(strconv.AppendQuoteRuneToGraphic(bytes.Clone(dst), r)),
		}
		if encode(gotPublic) != encode(wantPublic) {
			log.Fatalf("case %+v: public Go got %q, want %q", c, gotPublic, wantPublic)
		}
		custom := quotecheck.QuoteRune(r, c.Quote, c.ASCII, c.Graphic)
		c.Want = [3]string{custom, string(dst) + custom, string(dst) + quotecheck.EscapeRune(r, c.Quote, c.ASCII, c.Graphic)}
		if want := encode(append(wantPublic, c.Want[:]...)); lean != want {
			log.Fatalf("case %+v: Lean got %q, want %q", c, lean, want)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_QUOTE_RUNE", file.Name()))
	must(check.TestInPackage("strconv", "TestGoLeanQuoteRune",
		"difftest/strconv/quote-rune/testdata/export_test.go",
		"difftest/strconv/quote-rune/testdata/quote_rune_test.go"))
	fmt.Printf("%d rune cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
