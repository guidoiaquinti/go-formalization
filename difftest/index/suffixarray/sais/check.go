package main

import (
	"bufio"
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
)

type fixture struct {
	Text                  []byte
	Offset, Head, Scratch int
	Want                  string
}

func oracle(c fixture) string {
	suffixes := make([]int, len(c.Text))
	for i := range suffixes {
		suffixes[i] = i
	}
	slices.SortFunc(suffixes, func(a, b int) int { return bytes.Compare(c.Text[a:], c.Text[b:]) })
	out := make([]string, len(suffixes))
	for i, offset := range suffixes {
		out[i] = strconv.Itoa(offset)
	}
	head := c.Head
	if len(suffixes) > 1 {
		head = -1
	}
	cell := fmt.Sprintf("%d:%s", head, strings.Join(out, ","))
	return strings.Repeat(cell+"|", 3) + cell
}

func main() {
	f, err := os.CreateTemp("", "golean-sais-*.gob")
	must(err)
	defer os.Remove(f.Name())
	buf := bufio.NewWriter(f)
	enc := gob.NewEncoder(buf)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			fmt.Fprint(&input, c.Offset, " ", c.Head)
			for _, b := range c.Text {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
			must(enc.Encode(*c))
		}
		for i, got := range check.LeanRows("godiff-suffixarray-sais", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v yielded %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d SA-IS rows\n", label, len(rows))
	}
	var fixed []fixture
	limit := 1
	for length := 0; length <= 7; length++ {
		for code := range limit {
			digits := code
			text := make([]byte, length)
			for i := range text {
				text[i] = []byte{0, 1, 255}[digits%3]
				digits /= 3
			}
			for scratch := range 3 {
				fixed = append(fixed, fixture{text, 271 * (scratch % 2), 77, scratch, ""})
			}
		}
		limit *= 3
	}
	for scratch := range 3 {
		for _, text := range []string{"bababababababa", "mississippi", "banana_bandana", "aaaaaa", "ababbbabaababbbabaababbbaba"} {
			fixed = append(fixed, fixture{[]byte(text), 300, -23, scratch, ""})
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				text := make([]byte, r.Intn(65))
				alphabet := 256
				if i%3 != 0 {
					alphabet = 1 + r.Intn(10)
				}
				for j := range text {
					text[j] = byte(r.Intn(alphabet))
				}
				rows[i] = fixture{text, 310 * (i % 4 / 3), r.Intn(99) - 49, r.Intn(3), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(buf.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_SUFFIX_SAIS", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanSais", "difftest/index/suffixarray/sais/testdata/sais_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
