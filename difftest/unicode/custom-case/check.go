package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func output(selector int, r rune, ranges []unicode.CaseRange) string {
	found, converted := "nil", "panic"
	mapped, hadMapping := r, false
	defaults := [3]rune{unicode.ToUpper(r), unicode.ToLower(r), unicode.ToTitle(r)}
	if selector < 0 || selector >= unicode.MaxCase {
		mapped = unicode.ReplacementChar
	}
	for _, span := range ranges {
		if r < rune(span.Lo) || rune(span.Hi) < r {
			continue
		}
		found = fmt.Sprintf("%d:%d:%d:%d:%d", span.Lo, span.Hi, span.Delta[0], span.Delta[1], span.Delta[2])
		for i, delta := range span.Delta {
			value := r + delta
			if delta > unicode.MaxRune {
				value = rune(span.Lo)
				for value+1 < r {
					value += 2
				}
				if i == unicode.LowerCase {
					value++
				}
			}
			defaults[i] = value
			if i == selector {
				mapped, hadMapping = value, true
				converted = strconv.Itoa(int(value))
			}
		}
		break
	}
	return fmt.Sprintf("%s %s %d %t %d %d %d", found, converted, mapped, hadMapping,
		defaults[0], defaults[1], defaults[2])
}

func run() error {
	var input bytes.Buffer
	var expected []string
	add := func(selector int, r rune, ranges []unicode.CaseRange) {
		fmt.Fprintf(&input, "%d %d", selector, r)
		for _, span := range ranges {
			fmt.Fprintf(&input, " %d %d %d %d %d", span.Lo, span.Hi, span.Delta[0], span.Delta[1], span.Delta[2])
		}
		input.WriteByte('\n')
		expected = append(expected, output(selector, r, ranges))
	}
	for _, ranges := range [][]unicode.CaseRange{nil, {{Lo: 'A', Hi: 'Z'}}, unicode.TurkishCase,
		{{Lo: 0x1c4, Hi: 0x1c7, Delta: [3]rune{unicode.UpperLower, unicode.UpperLower, unicode.UpperLower}}}} {
		for _, r := range []rune{-1, 'A', 'I', 'Z', 'a', 'i', 'İ', 'ı', 0x1c3, 0x1c4, 0x1c5, 0x1c7, 0x1c8, unicode.MaxRune + 1} {
			for selector := -1; selector <= 3; selector++ {
				add(selector, r, ranges)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for sample := range 20_000 {
			lo := uint32(random.IntN(unicode.MaxRune - 900))
			var ranges []unicode.CaseRange
			for range random.IntN(21) {
				span := unicode.CaseRange{Lo: lo, Hi: lo + uint32(random.IntN(15))}
				for i := range span.Delta {
					span.Delta[i] = rune(random.IntN(61) - 30)
				}
				if random.IntN(3) == 0 {
					span.Delta = [3]rune{unicode.UpperLower, unicode.UpperLower, unicode.UpperLower}
				}
				ranges = append(ranges, span)
				lo = span.Hi + uint32(1+random.IntN(20))
			}
			r := rune(random.Uint32())
			if len(ranges) > 0 && sample%3 != 0 {
				span := ranges[random.IntN(len(ranges))]
				r = rune(span.Lo) + rune(random.IntN(int(span.Hi-span.Lo)+3)-1)
			}
			add(random.IntN(5)-1, r, ranges)
		}
	}
	lean := check.LeanRows("godiff-unicode-custom-case", len(expected), bytes.NewReader(input.Bytes()))
	f, err := os.CreateTemp("", "golean-custom-case-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	for i, row := range bytes.Split(input.Bytes(), []byte{'\n'})[:len(expected)] {
		if lean[i] != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, lean[i], expected[i])
		}
		if _, err := fmt.Fprintf(f, "%s|%s\n", expected[i], row); err != nil {
			return err
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_UNICODE_CUSTOM_CASE", f.Name()); err != nil {
		return err
	}
	const fixtures = "difftest/unicode/custom-case/testdata/"
	if err := check.TestInPackage("unicode", "TestGoLeanCustomCase", fixtures+"export_test.go", fixtures+"probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("Unicode custom case lookup, conversion and fallback: %d profiles agreed\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
