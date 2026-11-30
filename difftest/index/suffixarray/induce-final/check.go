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
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Text        []byte
	Mode, Size  int
	Left, Right []int
	Want        string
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

func partition(text []byte) ([]int, []bool) {
	suffixes := make([]int, len(text))
	for i := range suffixes {
		suffixes[i] = i
	}
	slices.SortFunc(suffixes, func(a, b int) int { return bytes.Compare(text[a:], text[b:]) })
	sType := make([]bool, len(text))
	for j := range text {
		sType[j] = bytes.Compare(text[j:], text[j+1:]) < 0
	}
	return suffixes, sType
}

// The native pass writes a cached cursor back only when the symbol changes.
func cachedOffsets(original []int, first, delta int, symbols []int) []int {
	remaining := slices.Clone(original)
	result := slices.Clone(original)
	last := first
	for _, symbol := range symbols {
		if symbol != last {
			result[last] = remaining[last]
			last = symbol
		}
		remaining[symbol] += delta
	}
	return result
}

func oracle(c fixture, size int) (left, right []int, lWire, sWire string) {
	text := c.Text
	order, sType := partition(text)
	count := make([]int, size)
	for _, b := range text {
		count[b]++
	}
	lower, upper := make([]int, size), make([]int, size)
	for i, total := 0, 0; i < size; i++ {
		lower[i] = total
		total += count[i]
		upper[i] = total
	}
	queue := slices.Clone(upper)
	left = make([]int, len(text))
	for _, suffix := range slices.Backward(order) {
		if suffix > 0 && sType[suffix] && !sType[suffix-1] {
			symbol := text[suffix]
			queue[symbol]--
			left[queue[symbol]] = suffix
		}
	}
	// L-type suffixes occupy the front of each character bucket in final order.
	right = slices.Clone(left)
	for i, pos := range order {
		if !sType[pos] {
			right[i] = pos
			if pos > 0 && sType[pos-1] {
				right[i] = -pos
			}
		}
	}
	last := int(text[len(text)-1])
	leftSymbols := []int{last}
	for _, pos := range right {
		if pos > 0 {
			leftSymbols = append(leftSymbols, int(text[pos-1]))
		}
	}
	// An S-type predecessor queues its successor in reverse suffix order.
	var rightSymbols []int
	for _, pos := range slices.Backward(order) {
		if pos > 0 && sType[pos-1] {
			rightSymbols = append(rightSymbols, int(text[pos-1]))
		}
	}
	makeWire := func(output, bucket []int) string {
		freq := ""
		if c.Mode != 0 {
			freq = runs(append(slices.Clone(count), 91, 92))
		}
		return fmt.Sprintf("%s/%s/%s", runs(append(slices.Clone(output), 95, 96)),
			runs(append(bucket, 93, 94)), freq)
	}
	return left, right, makeWire(right, cachedOffsets(lower, last, 1, leftSymbols)),
		makeWire(order, cachedOffsets(upper, 0, -1, rightSymbols))
}

func main() {
	f, err := os.CreateTemp("", "golean-final-induced-*.gob")
	must(err)
	defer os.Remove(f.Name())
	buf := bufio.NewWriter(f)
	enc := gob.NewEncoder(buf)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			left, right, byteL, byteS := oracle(*c, 256)
			_, _, intL, intS := oracle(*c, c.Size)
			c.Left, c.Right = left, right
			c.Want = strings.Join([]string{byteL, byteL, intL, intL, byteS, byteS, intS, intS}, "|")
			fmt.Fprint(&input, c.Mode, " ", c.Size, " ", len(c.Text))
			for _, b := range c.Text {
				fmt.Fprint(&input, " ", b)
			}
			for _, state := range [][]int{left, right} {
				for _, v := range state {
					fmt.Fprint(&input, " ", v)
				}
			}
			fmt.Fprintln(&input)
			must(enc.Encode(*c))
		}
		for i, got := range check.LeanRows("godiff-suffixarray-induce-final", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v yielded %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d final induced pass rows\n", label, len(rows))
	}
	var fixed []fixture
	codes := 9
	for length := 2; length <= 7; length++ {
		for code := range codes {
			digits := code
			text := make([]byte, length)
			for i := range text {
				text[i] = byte(digits % 3)
				digits /= 3
			}
			for mode := range 3 {
				fixed = append(fixed, fixture{Text: text, Mode: mode, Size: 3})
			}
		}
		codes *= 3
	}
	for mode := range 3 {
		for _, text := range [][]byte{{255, 0, 255, 0, 255}, {255, 254, 254, 255, 1, 255}, {0, 0, 0}, {255, 255}} {
			fixed = append(fixed, fixture{Text: text, Mode: mode, Size: 256})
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
				text := make([]byte, 2+r.Intn(43))
				for j := range text {
					text[j] = byte(r.Intn(size))
				}
				rows[i] = fixture{Text: text, Mode: r.Intn(3), Size: size}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(buf.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_SUFFIX_INDUCE_FINAL", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanInduceFinal", "difftest/index/suffixarray/induce-final/testdata/induce_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
