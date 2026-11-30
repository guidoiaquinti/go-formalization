package main

import (
	"bytes"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var want []string
	var spacing bytes.Buffer
	var wantSpacing []string
	for phase := range 7 {
		for depth := range 4 {
			if (phase < 2) != (depth == 0) {
				continue
			}
			for flags := range 8 {
				for _, leading := range []int{0, 1, 5} {
					for _, indent := range []int{0, 1, 7} {
						count := 0
						if phase == 3 || phase == 6 {
							count = 1 + (flags >> 1 & 1)
						}
						if phase == 5 {
							count = 1 + (flags & 1)
						} else if depth > 0 && flags&4 != 0 {
							count += 1 + leading + depth*indent
						}
						fmt.Fprintln(&wire, phase, depth, flags, leading, indent)
						want = append(want, strconv.Itoa(count))
						for _, next := range []int{'"', ']', '}'} {
							fmt.Fprintln(&spacing, phase, depth, flags, leading, indent, next)
							closing := next != '"'
							whitespace := "255,0"
							if phase == 5 {
								if flags&1 != 0 {
									whitespace += ",32"
								}
							} else {
								if !closing && (phase == 3 || phase == 6) && flags&2 != 0 {
									whitespace += ",32"
								}
								if flags&4 != 0 && depth > 0 && (!closing || phase == 3 || phase == 6) {
									repeats := depth
									if closing {
										repeats--
									}
									whitespace += ",10" + strings.Repeat(",32", leading) + strings.Repeat(",9", repeats*indent)
								}
							}
							appended := "255,0"
							n := depth - 1
							if n != 0 {
								appended += ",10" + strings.Repeat(",32", leading) + strings.Repeat(",9", max(n-1, 0)*indent)
							}
							wantSpacing = append(wantSpacing, whitespace+"|"+appended)
						}
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-count-encoder-delim-whitespace", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, expected %q", i, got, want[i])
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-count-encoder-delim-whitespace", len(wantSpacing), &spacing) {
		if got != wantSpacing[i] {
			log.Fatalf("spacing row %d: Lean %q, expected %q", i, got, wantSpacing[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanEncoderDelimWhitespace", "difftest/encoding/json/jsontext/count-encoder-delim-whitespace/testdata/count_test.go"); err != nil {
		log.Fatal(err)
	}
}
