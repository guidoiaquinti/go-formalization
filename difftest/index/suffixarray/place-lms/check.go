package main

import (
	"bufio"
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
	Text       []byte
	Mode, Size int
	Want       string
}

func runs(values []int) string {
	var cells []string
	for i, v := range values {
		if i == 0 || values[i-1] != v {
			cells = append(cells, fmt.Sprintf("%d:%d", i, v))
		}
	}
	return strings.Join(cells, ",")
}

func oracle(text []byte, size, mode int) string {
	frequencies := make([]int, size)
	for _, b := range text {
		frequencies[b]++
	}
	total := 0
	buckets := make([]int, size)
	for i, f := range frequencies {
		total += f
		buckets[i] = total
	}
	var starts []int
	for i := 1; i+1 < len(text); i++ {
		if bytes.Compare(text[i-1:], text[i:]) > 0 && bytes.Compare(text[i:], text[i+1:]) < 0 {
			starts = append(starts, i)
		}
	}
	suffixes := make([]int, len(text))
	for i := len(starts) - 1; i >= 0; i-- {
		pos := starts[i]
		symbol := text[pos]
		buckets[symbol]--
		if i != 0 || len(starts) == 1 {
			suffixes[buckets[symbol]] = pos
		}
	}
	freq := ""
	if mode != 0 {
		freq = runs(append(frequencies, 91, 92))
	}
	return fmt.Sprintf("%d/%s/%s/%s", len(starts), runs(append(suffixes, 95, 96)), runs(append(buckets, 93, 94)), freq)
}

func main() {
	f, err := os.CreateTemp("", "golean-lms-placement-*.gob")
	must(err)
	defer os.Remove(f.Name())
	buf := bufio.NewWriter(f)
	enc := gob.NewEncoder(buf)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			fmt.Fprint(&input, c.Mode, " ", c.Size)
			for _, b := range c.Text {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
			a, b := oracle(c.Text, 256, c.Mode), oracle(c.Text, c.Size, c.Mode)
			c.Want = strings.Join([]string{a, a, b, b}, "|")
			must(enc.Encode(*c))
		}
		for i, got := range check.LeanRows("godiff-suffixarray-place-lms", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v yielded %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d LMS placement rows\n", label, len(rows))
	}
	var fixed []fixture
	codes := 1
	for length := 0; length <= 7; length++ {
		for code := range codes {
			digits := code
			text := make([]byte, length)
			for i := range text {
				text[i] = byte(digits % 3)
				digits /= 3
			}
			for mode := range 3 {
				fixed = append(fixed, fixture{text, mode, 3, ""})
			}
		}
		codes *= 3
	}
	for mode := range 3 {
		for _, text := range [][]byte{{255, 0, 255, 0, 255}, {255, 254, 254, 255, 1, 255}, {0, 0, 0}, {255, 255}} {
			fixed = append(fixed, fixture{text, mode, 256, ""})
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				size := 1 + r.Intn(10)
				if i%5 == 0 {
					size = 256
				}
				text := make([]byte, r.Intn(45))
				for j := range text {
					text[j] = byte(r.Intn(size))
				}
				rows[i] = fixture{text, r.Intn(3), size, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(buf.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_SUFFIX_LMS_PLACEMENT", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanLmsPlacement", "difftest/index/suffixarray/place-lms/testdata/place_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
