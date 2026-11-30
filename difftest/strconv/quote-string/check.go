package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"github.com/guidoiaquinti/go-formalization/difftest/strconv/internal/quotecheck"
)

type fixture struct {
	Input          string
	Quote          byte
	ASCII, Graphic bool
	Prefix         []byte
	Want           [2]string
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
	for first := range 256 {
		cases = append(cases, fixture{Input: string([]byte{byte(first)}), Quote: byte(first),
			ASCII: first%2 == 0, Graphic: first%3 == 0})
		for second := range 256 {
			cases = append(cases, fixture{Input: string([]byte{byte(first), byte(second)}),
				Quote: byte(first), ASCII: first%2 == 0, Graphic: second%2 == 0})
		}
	}
	for flags := range 4 {
		for q := range 256 {
			for _, input := range []string{"", "a\x00\\\"", "\xff\xed\xa0\x80", "é\u00a0😀", "\uFFFD\xf0\x9f"} {
				cases = append(cases, fixture{Input: input, Quote: byte(q), ASCII: flags&1 != 0,
					Graphic: flags&2 != 0, Prefix: []byte{0, 255, 64}})
			}
		}
	}
	boundaries := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			var input strings.Builder
			for range random.Intn(17) {
				if i%3 == 0 {
					input.WriteRune(rune(random.Intn(0x110000)))
				} else {
					input.WriteByte(byte(random.Uint32()))
				}
			}
			prefix := make([]byte, random.Intn(9))
			random.Read(prefix)
			cases = append(cases, fixture{Input: input.String(), Quote: byte(random.Uint32()),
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
		fmt.Fprint(&input, c.Quote, " ", ascii, " ", graphic, " ", len(c.Prefix))
		for _, byteList := range [][]byte{c.Prefix, []byte(c.Input)} {
			for _, value := range byteList {
				fmt.Fprint(&input, " ", value)
			}
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-strconv-quote-string")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-strconv-quote-string", len(cases), &input) {
		c := cases[i]
		raw, dst := c.Input, c.Prefix
		basic := quotecheck.QuoteString(raw, '"', false, false)
		ascii := quotecheck.QuoteString(raw, '"', true, false)
		graphic := quotecheck.QuoteString(raw, '"', false, true)
		wantPublic := []string{basic, ascii, graphic, string(dst) + basic, string(dst) + ascii, string(dst) + graphic}
		gotPublic := []string{
			strconv.Quote(raw), strconv.QuoteToASCII(raw), strconv.QuoteToGraphic(raw),
			string(strconv.AppendQuote(bytes.Clone(dst), raw)),
			string(strconv.AppendQuoteToASCII(bytes.Clone(dst), raw)),
			string(strconv.AppendQuoteToGraphic(bytes.Clone(dst), raw)),
		}
		if !slices.Equal(gotPublic, wantPublic) {
			log.Fatalf("input %q: public Go got %q, want %q", raw, gotPublic, wantPublic)
		}
		custom := quotecheck.QuoteString(raw, c.Quote, c.ASCII, c.Graphic)
		c.Want = [2]string{custom, string(dst) + custom}
		if want := encode(append(wantPublic, c.Want[:]...)); lean != want {
			log.Fatalf("case %+v: Lean got %q, want %q", c, lean, want)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_QUOTE_STRING", file.Name()))
	must(check.TestInPackage("strconv", "TestGoLeanQuoteString",
		"difftest/strconv/quote-string/testdata/export_test.go",
		"difftest/strconv/quote-string/testdata/quote_string_test.go"))
	fmt.Printf("%d strings agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
