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
	Depth, Fan, Leaf, Flags, Length, Cut, Recycle, Free, Op int
	Raw, Want                                               string
}

func main() {
	var cases []fixture
	for depth := range 4 {
		for fan := 1; fan <= 3; fan++ {
			for _, leaf := range []int{2, 3, 4, 6, 18} {
				for length := range 6 {
					for cut := 0; cut <= length; cut++ {
						for recycle := range 2 {
							for free := range 2 {
								raw := []string{"", "a", "ab", "abc", "ĉé𐀀", "\xff\x80\x00", "\x00", "\xf0\x80"}[len(cases)%8]
								cases = append(cases, fixture{
									Depth: depth, Fan: fan, Leaf: leaf, Flags: len(cases) % 256, Length: length, Cut: cut,
									Recycle: recycle, Free: free, Op: len(cases) % 256, Raw: raw,
								})
							}
						}
					}
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			n := random.Intn(6)
			raw := make([]byte, random.Intn(20))
			_, err := random.Read(raw)
			must(err)
			cases = append(cases, fixture{
				Depth: random.Intn(4), Fan: 1 + random.Intn(3), Leaf: []int{2, 3, 4, 6, 18}[random.Intn(5)],
				Flags: random.Intn(1 << 16), Length: n, Cut: random.Intn(n + 1), Recycle: random.Intn(2), Free: random.Intn(2),
				Op: random.Intn(256), Raw: string(raw),
			})
		}
	}
	file, err := os.CreateTemp("", "golean-regexp-parser-leading")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for start := 0; start < len(cases); start += 2500 {
		block := cases[start:min(start+2500, len(cases))]
		var input bytes.Buffer
		for _, c := range block {
			fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d", c.Depth, c.Fan, c.Leaf, c.Flags, c.Length, c.Cut, c.Recycle, c.Free, c.Op)
			for i := range len(c.Raw) {
				fmt.Fprintf(&input, " %d", c.Raw[i])
			}
			input.WriteByte('\n')
		}
		for i, lean := range check.LeanRows("godiff-regexp-parser-leading", len(block), &input) {
			c := block[i]
			c.Want = lean
			must(encoder.Encode(c))
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_PARSER_LEADING", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanParserLeading",
		"difftest/regexp/syntax/parser-leading/testdata/parser_leading_test.go"))
	fmt.Printf("%d parser leading cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
