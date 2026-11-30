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

func lmsPositions(text []byte) []int {
	var out []int
	for i := 1; i+1 < len(text); i++ {
		if bytes.Compare(text[i-1:], text[i:]) > 0 && bytes.Compare(text[i:], text[i+1:]) < 0 {
			out = append(out, i)
		}
	}
	return out
}

// The oracle updates every cursor eagerly and separately records which
// updates become visible when an insertion changes buckets.
func runPass(text []byte, initial, starts []int, left bool) ([]int, []int) {
	sa := slices.Clone(initial)
	offsets := slices.Clone(starts)
	visible := slices.Clone(starts)
	lastSymbol := 0
	insert := func(pos int, negate bool) {
		symbol := int(text[pos])
		if symbol != lastSymbol {
			visible[lastSymbol] = offsets[lastSymbol]
		}
		lastSymbol = symbol
		slot := offsets[symbol]
		if left {
			offsets[symbol]++
		} else {
			slot--
			offsets[symbol] = slot
		}
		if negate {
			pos = -pos
		}
		sa[slot] = pos
	}
	if left {
		last := len(text) - 1
		lastSymbol = int(text[last])
		insert(last, text[last-1] < text[last])
		for i := range sa {
			q := sa[i]
			if q < 0 {
				sa[i] = -q
			} else if q > 0 {
				sa[i] = 0
				k := q - 1
				insert(k, text[k-1] < text[k])
			}
		}
	} else {
		top := len(sa)
		for i := len(sa) - 1; i >= 0; i-- {
			q := sa[i]
			sa[i] = 0
			if q < 0 {
				top--
				sa[top] = -q
			} else if q > 0 {
				k := q - 1
				insert(k, text[k-1] > text[k])
			}
		}
	}
	return sa, visible
}

func oracle(c fixture, size int) (left, right []int, lWire, sWire string) {
	text := c.Text
	lms := lmsPositions(text)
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
	for _, pos := range slices.Backward(lms[1:]) {
		symbol := text[pos]
		queue[symbol]--
		left[queue[symbol]] = pos
	}
	right, lBucket := runPass(text, left, lower, true)
	compact, sBucket := runPass(text, right, upper, false)
	makeWire := func(output, bucket []int) string {
		freq := ""
		if c.Mode != 0 {
			freq = runs(append(slices.Clone(count), 91, 92))
		}
		return fmt.Sprintf("%s/%s/%s", runs(append(slices.Clone(output), 95, 96)),
			runs(append(bucket, 93, 94)), freq)
	}
	return left, right, makeWire(right, lBucket), makeWire(compact, sBucket)
}

func main() {
	f, err := os.CreateTemp("", "golean-substring-induced-*.gob")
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
		for i, got := range check.LeanRows("godiff-suffixarray-induce-sub", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v yielded %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d substring induced pass rows\n", label, len(rows))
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
			if len(lmsPositions(text)) < 2 {
				continue
			}
			for mode := range 3 {
				fixed = append(fixed, fixture{Text: text, Mode: mode, Size: 3})
			}
		}
		codes *= 3
	}
	for mode := range 3 {
		for _, text := range [][]byte{{255, 0, 255, 0, 255}, {255, 254, 254, 255, 1, 255}, {255, 0, 255, 1, 255, 255}, {255, 1, 254, 0, 255, 1, 255}} {
			fixed = append(fixed, fixture{Text: text, Mode: mode, Size: 256})
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				size := 2 + r.Intn(9)
				if i%5 == 0 {
					size = 256
				}
				for {
					text := make([]byte, 5+r.Intn(40))
					for j := range text {
						text[j] = byte(r.Intn(size))
					}
					if len(lmsPositions(text)) >= 2 {
						rows[i] = fixture{Text: text, Mode: r.Intn(3), Size: size}
						break
					}
				}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(buf.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_SUFFIX_INDUCE_SUB", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanInduceSub", "difftest/index/suffixarray/induce-sub/testdata/induce_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
