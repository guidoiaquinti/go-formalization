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

type expression struct {
	Op, Flags int
	Runes     []rune
}
type fixture struct {
	Cleanable, Left, Right, Bottom expression
	Capacity, Count, Bar, Free     int
	Want                           string
}

func main() {
	classes := []expression{
		{3, 0, []rune{'K'}}, {3, 1, []rune{'K'}}, {3, 0, []rune{'\n'}}, {3, 1, []rune{'ſ'}}, {3, 1, []rune{'s'}},
		{4, 0, nil}, {4, 0, []rune{0, unicode.MaxRune}}, {4, 0, []rune{0, 9, 11, unicode.MaxRune}},
		{4, 0, []rune{'B', 'Z', 9, 10, 'A', 'B'}}, {5, 0, nil}, {6, 0, nil},
	}
	var cases []fixture
	for _, left := range classes {
		for _, right := range classes {
			for count := range 5 {
				for _, bar := range []int{128, 129, 3} {
					for _, spare := range []int{0, 99, 100, 101} {
						cases = append(cases, fixture{Left: left, Right: right, Cleanable: left, Bottom: expression{2, 0, nil},
							Count: count, Bar: bar, Capacity: len(left.Runes) + spare, Free: 5 * (count % 2)})
					}
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		class := func() expression {
			if random.Intn(3) == 0 {
				return classes[random.Intn(len(classes))]
			}
			op := 3 + random.Intn(4)
			expr := expression{Op: op, Flags: random.Intn(256)}
			if op == 3 {
				expr.Runes = []rune{rune(random.Intn(130))}
			}
			if op == 4 {
				for range random.Intn(5) {
					lo := rune(random.Intn(130))
					expr.Runes = append(expr.Runes, lo, lo+rune(random.Intn(8)))
				}
			}
			return expr
		}
		for i := range 20_000 {
			left, right, cleanable := class(), class(), class()
			if i%3 == 0 {
				right = expression{Op: 2, Flags: 1}
			}
			cases = append(cases, fixture{Left: left, Right: right, Cleanable: cleanable, Bottom: class(),
				Count: random.Intn(5), Bar: []int{128, 129, 129, 129, 3}[random.Intn(5)],
				Capacity: len(cleanable.Runes) + random.Intn(125), Free: 5 * random.Intn(2)})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintf(&input, "%d %d %d %d", c.Capacity, c.Count, c.Bar, c.Free)
		for _, node := range []expression{c.Cleanable, c.Left, c.Right, c.Bottom} {
			fmt.Fprintf(&input, " %d %d %d", node.Op, node.Flags, len(node.Runes))
			for _, r := range node.Runes {
				fmt.Fprintf(&input, " %d", r)
			}
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-regexp-alternation-classes")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-regexp-alternation-classes", len(cases), &input) {
		c := cases[i]
		c.Want = lean
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_ALTERNATION_CLASSES", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanAlternationClasses",
		"difftest/regexp/syntax/alternation-classes/testdata/alternation_classes_test.go"))
	fmt.Printf("%d alternation class cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
