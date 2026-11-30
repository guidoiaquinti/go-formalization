package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Backing, Class []rune
	Table          []uint32
	Size           int
	Point          rune
	Fold           bool
	Want           string
}

func fixtures() []fixture {
	classes := [][]rune{nil, {0, unicode.MaxRune}, {'a', 'z'}, {'k', 'k', 'S', 'S'}, {70, 74, 65, 80},
		{0x1e940, 0x1e947}, {62, 68}, {0, 0}, {unicode.MaxRune, unicode.MaxRune}}
	tables := [][]uint32{nil, {0, unicode.MaxRune, 1}, {4, 6, 1, 8, 14, 2, 0x10000, 0x10020, 8},
		{0, 0, 1, unicode.MaxRune, unicode.MaxRune, 1}}
	var cases []fixture
	for _, class := range classes {
		for _, table := range tables {
			for _, point := range []rune{0, 'K', 'k', 'S', 's', 'ſ', 'K', 0x1e943, unicode.MaxRune} {
				for _, fold := range []bool{false, true} {
					for size := range 4 {
						cases = append(cases, fixture{
							Backing: []rune{65, 70, 100, 103, 9, 10}, Size: size, Class: class, Table: table, Point: point, Fold: fold,
						})
					}
				}
			}
		}
	}
	return cases
}

func seeded(seed int64) []fixture {
	random := rand.New(rand.NewSource(seed))
	samplePoint := func() rune {
		switch random.Intn(4) {
		case 0:
			return rune(64 + random.Intn(100))
		case 1:
			return rune(0x370 + random.Intn(120))
		case 2:
			return rune(0x1e910 + random.Intn(55))
		default:
			return rune(random.Intn(unicode.MaxRune - 20))
		}
	}
	ranges := func(n int) []rune {
		var pairs []rune
		for range n {
			lo := samplePoint()
			pairs = append(pairs, lo, lo+rune(random.Intn(8)))
		}
		return pairs
	}
	var cases []fixture
	for range 20_000 {
		size := random.Intn(5)
		var table []uint32
		for _, base := range []uint32{0, 0x10000, 0x10ff00} {
			for range random.Intn(4) {
				stride := uint32(1 + random.Intn(10))
				lo := base + uint32(random.Intn(4))
				hi := lo + stride*uint32(random.Intn(5))
				table = append(table, lo, hi, stride)
				base = hi + 1
			}
		}
		cases = append(cases, fixture{Backing: ranges(size + random.Intn(4)), Class: ranges(random.Intn(6)),
			Size: size, Point: samplePoint(), Fold: random.Intn(2) == 1, Table: table})
	}
	return cases
}

func main() {
	cases := fixtures()
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		cases = append(cases, seeded(seed)...)
	}
	var input bytes.Buffer
	for _, c := range cases {
		fold := 0
		if c.Fold {
			fold = 1
		}
		fmt.Fprintf(&input, "%d %d %d %d %d", len(c.Backing)/2, c.Size, len(c.Class)/2, c.Point, fold)
		for _, group := range [][]rune{c.Backing, c.Class} {
			for _, value := range group {
				fmt.Fprintf(&input, " %d", value)
			}
		}
		for _, value := range c.Table {
			fmt.Fprintf(&input, " %d", value)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-regexp-class-expansion")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-regexp-class-expansion", len(cases), &input) {
		c := cases[i]
		c.Want = lean
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_CLASS_EXPANSION", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanClassExpansion",
		"difftest/regexp/syntax/class-expansion/testdata/class_expansion_test.go"))
	fmt.Printf("%d class expansion cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
