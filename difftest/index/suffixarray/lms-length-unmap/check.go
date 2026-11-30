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

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Text                []byte
	Starts, Permutation []int
	Want                string
}

func main() {
	f, err := os.CreateTemp("", "golean-suffix-lms-length-unmap-")
	must(err)
	defer os.Remove(f.Name())
	out := bufio.NewWriter(f)
	enc := gob.NewEncoder(out)
	var fixed []fixture
	limit := 1
	for size := 0; size <= 8; size++ {
		for code := range limit {
			p := code
			text := make([]byte, size)
			for i := range text {
				text[i] = []byte{0, 1, 255}[p%3]
				p /= 3
			}
			starts := lmsStarts(text)
			order := make([]int, len(starts))
			for i := range order {
				order[i] = len(order) - 1 - i
			}
			fixed = append(fixed, fixture{text, starts, order, ""})
		}
		limit *= 3
	}
	compare("fixed", fixed, enc)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				text := make([]byte, rng.Intn(45))
				rng.Read(text)
				if i%3 == 0 {
					for j := range text {
						text[j] %= 4
					}
				}
				starts := lmsStarts(text)
				rows[i] = fixture{text, starts, rng.Perm(len(starts)), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows, enc)
		}
	}
	must(out.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_SUFFIX_LMS_LENGTH_UNMAP", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanLmsLengthUnmap", "difftest/index/suffixarray/lms-length-unmap/testdata/lms_test.go"))
}

func lmsStarts(text []byte) []int {
	var out []int
	isS := false
	for i := 0; i+1 < len(text); i++ {
		nextS := slices.Compare(text[i:], text[i+1:]) < 0
		if !isS && nextS && i != 0 {
			out = append(out, i)
		}
		isS = nextS
	}
	return out
}

func compare(label string, rows []fixture, enc *gob.Encoder) {
	var input bytes.Buffer
	for _, r := range rows {
		fmt.Fprint(&input, len(r.Text))
		for _, b := range r.Text {
			fmt.Fprint(&input, " ", b)
		}
		for _, j := range r.Permutation {
			fmt.Fprint(&input, " ", j)
		}
		fmt.Fprintln(&input)
	}
	for i, want := range check.LeanRows("godiff-suffixarray-lms-length-unmap", len(rows), &input) {
		r := rows[i]
		r.Want = want
		must(enc.Encode(r))
	}
	fmt.Printf("suffix LMS length/unmap %s: %d Lean rows\n", label, len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
