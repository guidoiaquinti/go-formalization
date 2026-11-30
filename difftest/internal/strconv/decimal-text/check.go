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
)

type fixture struct {
	Digits              string
	Point, Start, Count int
	Negative, Truncated bool
	Want                string
}

func expected(c fixture) string {
	text := "0"
	if c.Digits != "" {
		var body strings.Builder
		if c.Point <= 0 {
			body.WriteString("0.")
		}
		for position := min(0, c.Point); position < max(len(c.Digits), c.Point); position++ {
			if position == c.Point && position > 0 {
				body.WriteByte('.')
			}
			if position < 0 || position >= len(c.Digits) {
				body.WriteByte('0')
			} else {
				body.WriteByte(c.Digits[position])
			}
		}
		text = body.String()
	}
	trimmed := strings.TrimRight(c.Digits, "0")
	point := c.Point
	if trimmed == "" {
		point = 0
	}
	backing := c.Digits + "\x11\xff"
	zeros := strings.Repeat("0", c.Count)
	after := backing[:c.Start] + zeros + backing[c.Start+c.Count:]
	return fmt.Sprintf("x%x %d %d %d x%x", text, len(trimmed), point, c.Count, after)
}

func main() {
	var cases []fixture
	for _, digits := range []string{"", "0", "000", "9", "10", "1234", "6\x00\xff00", strings.Repeat("9", 800), strings.Repeat("0", 800)} {
		for _, point := range []int{-1000, -1, 0, 1, 2, len(digits) - 1, len(digits), len(digits) + 1, 1000} {
			for flags := range 4 {
				for _, window := range [][2]int{{0, 0}, {0, len(digits) + 2}, {len(digits), 2}, {1, 1}} {
					cases = append(cases, fixture{Digits: digits, Point: point, Start: window[0], Count: window[1],
						Negative: flags&1 != 0, Truncated: flags&2 != 0})
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			digits := make([]byte, random.Intn(33))
			for n := range digits {
				digits[n] = '0' + byte(random.Intn(10))
				if i%7 == 0 {
					digits[n] = byte(random.Uint32())
				}
			}
			for end := len(digits) - random.Intn(len(digits)+1); i%3 == 0 && end < len(digits); end++ {
				digits[end] = '0'
			}
			start := random.Intn(len(digits) + 3)
			cases = append(cases, fixture{
				Digits: string(digits), Point: random.Intn(len(digits)+25) - 12,
				Start: start, Count: random.Intn(len(digits) + 3 - start),
				Negative: i%2 == 0, Truncated: i%4 < 2,
			})
		}
	}

	var input bytes.Buffer
	for _, c := range cases {
		negative, truncated := 0, 0
		if c.Negative {
			negative = 1
		}
		if c.Truncated {
			truncated = 1
		}
		fmt.Fprint(&input, c.Point, " ", negative, " ", truncated, " ", c.Start, " ", c.Count)
		for i := range len(c.Digits) {
			fmt.Fprint(&input, " ", c.Digits[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-strconv-decimal-text")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-internal-strconv-decimal-text", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if lean != c.Want {
			log.Fatalf("case %+v: Lean got %q", c, lean)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_DECIMAL_TEXT", file.Name()))
	must(check.TestInPackage("internal/strconv", "TestGoLeanDecimalText",
		"difftest/internal/strconv/decimal-text/testdata/export_test.go",
		"difftest/internal/strconv/decimal-text/testdata/decimal_text_test.go"))
	fmt.Printf("%d decimal cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
