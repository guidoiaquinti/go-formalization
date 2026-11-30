package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Count, Lower, Upper, LowerFlags, UpperFlags, Source, Flags, Free, Captures int
	Rune, RuneFlags, Operator, Repeat, Min, Max, Nested, Short                 int
	Perl, Want                                                                 string
}

func main() {
	perl := []string{"", "i)", "mi:", "-i:", "im-sU)", "-:", "i-)", "i--i)", "q:", "P", "P<", "P<>", "<>",
		"P<identifier_123>tail", "<0>tail", "<a-b>", "<unknown", "<\xff>", "<abc\xff", "P<☀>", "<x>\xff", "i\xff", "-U)", "m-m:"}
	var cases []fixture
	for count := range 4 {
		for _, lower := range []int{2, 3, 6} {
			for _, upper := range []int{3, 6, 17, 128} {
				for flags := range 4 {
					for in := range 6 {
						for free := range 2 {
							n := len(cases)
							cases = append(cases, fixture{
								Count: count, Lower: lower, Upper: upper, Source: in, Flags: flags*32 | in,
								LowerFlags: flags % 2, UpperFlags: in % 2, Free: free, Captures: flags,
								Rune: []int{-1, 0, 'K', 'k', 'K', 'α'}[in], RuneFlags: in % 2, Operator: []int{2, 6, 7, 128, 129}[n%5],
								Repeat: []int{14, 15, 16, 17}[n%4], Min: []int{0, 1, 2, 999, 1000}[n%5], Max: []int{-1, 0, 1, 2, 1000}[n%5],
								Nested: n % 2, Short: n / 2 % 2, Perl: perl[n%len(perl)],
							})
						}
					}
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			length := random.Intn(18)
			raw := make([]byte, length)
			_, err := random.Read(raw)
			must(err)
			if i%3 == 0 {
				raw = []byte(perl[random.Intn(len(perl))])
			}
			m := random.Intn(1001)
			n := m + random.Intn(1001-m)
			if random.Intn(3) == 0 {
				n = -1
			}
			cases = append(cases, fixture{
				Count: random.Intn(4), Lower: []int{2, 3, 6}[random.Intn(3)], Upper: []int{3, 6, 17, 128}[random.Intn(4)],
				Source: random.Intn(6), Flags: random.Intn(65536), LowerFlags: random.Intn(65536), UpperFlags: random.Intn(65536),
				Free: random.Intn(2), Captures: random.Intn(50), Rune: random.Intn(0x10ffff), RuneFlags: random.Intn(65536),
				Operator: []int{2, 6, 7, 128, 129}[random.Intn(5)], Repeat: 14 + random.Intn(4), Min: m, Max: n,
				Nested: random.Intn(2), Short: random.Intn(2), Perl: string(raw),
			})
		}
	}
	file, err := os.CreateTemp("", "golean-regexp-parser-stack")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for start := 0; start < len(cases); start += 2000 {
		block := cases[start:min(start+2000, len(cases))]
		var input bytes.Buffer
		for _, c := range block {
			fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d", c.Count, c.Lower, c.Upper,
				c.LowerFlags, c.UpperFlags, c.Source, c.Flags, c.Free, c.Captures, c.Rune, c.RuneFlags, c.Operator,
				c.Repeat, c.Min, c.Max, c.Nested, c.Short)
			for i := range len(c.Perl) {
				fmt.Fprintf(&input, " %d", c.Perl[i])
			}
			input.WriteByte('\n')
		}
		for i, lean := range check.LeanRows("godiff-regexp-parser-stack", len(block), &input) {
			c := block[i]
			c.Want = lean
			must(encoder.Encode(c))
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_PARSER_STACK", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanParserStack",
		"difftest/regexp/syntax/parser-stack/testdata/parser_stack_test.go",
		"difftest/regexp/syntax/parser-leading/testdata/parser_leading_test.go"))
	fmt.Printf("%d parser stack cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
