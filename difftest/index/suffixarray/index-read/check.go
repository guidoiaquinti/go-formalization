package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Data                    []byte
	Offsets                 []int
	Wire                    []byte
	OldLen, Capacity, Width int
	Threshold, WantWidth    int
	Reuse                   bool
}

func intHeader(value int) []byte {
	var header [binary.MaxVarintLen64]byte
	binary.PutVarint(header[:], int64(value))
	return header[:]
}

func newFixture(data []byte, offsets []int, cuts []int, oldLen, capacity, width, threshold int) fixture {
	size := len(data)
	c := fixture{Data: data, Offsets: offsets, Wire: append(intHeader(size), data...),
		OldLen: oldLen, Capacity: capacity, Width: width, Threshold: threshold}
	targetWidth := 1
	if size > threshold {
		targetWidth = 2
	}
	// A reused receiver must have the requested size in its allowed range
	// and must either have a matching representation or be the nil empty index.
	c.Reuse = size >= (capacity+1)/2 && size <= capacity && (width == 0 || width == targetWidth)
	c.WantWidth = targetWidth
	if c.Reuse {
		c.WantWidth = width
	}
	start := 0
	for _, end := range cuts {
		var payload []byte
		for _, entry := range offsets[start:end] {
			payload = binary.AppendUvarint(payload, uint64(entry))
		}
		c.Wire = append(c.Wire, intHeader(len(payload)+binary.MaxVarintLen64)...)
		c.Wire = append(c.Wire, payload...)
		start = end
	}
	c.Wire = append(c.Wire, 0xb7, 0x5a)
	return c
}

func order(data []byte) []int {
	offsets := make([]int, len(data))
	for i := range offsets {
		offsets[i] = i
	}
	slices.SortFunc(offsets, func(i, j int) int { return bytes.Compare(data[i:], data[j:]) })
	return offsets
}

func expected(c fixture) string {
	reuse := 0
	if c.Reuse {
		reuse = 1
	}
	data := make([]string, len(c.Data))
	for i, b := range c.Data {
		data[i] = strconv.Itoa(int(b))
	}
	offsets := make([]string, len(c.Offsets))
	for i, n := range c.Offsets {
		offsets[i] = strconv.Itoa(n)
	}
	return fmt.Sprintf("%d/%d/2/%s/%s", reuse, c.WantWidth, strings.Join(data, ","), strings.Join(offsets, ","))
}

func main() {
	file, err := os.CreateTemp("", "golean-suffixarray-index-read-*.gob")
	must(err)
	defer os.Remove(file.Name())
	out := bufio.NewWriter(file)
	enc := gob.NewEncoder(out)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			must(enc.Encode(c))
			fmt.Fprint(&input, c.Capacity, " ", c.Threshold, " ", c.Width)
			for _, b := range c.Wire {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-suffixarray-index-read", len(cases), &input) {
			if want := expected(cases[i]); got != want {
				log.Fatalf("%s case %d: Lean disagrees for len=%d, cap=%d, width=%d, threshold=%d",
					label, i, len(cases[i].Data), cases[i].Capacity, cases[i].Width, cases[i].Threshold)
			}
		}
		fmt.Printf("%s: %d canonical index streams agree with Lean\n", label, len(cases))
	}
	var boundaries []fixture
	for n := range 8 {
		data := bytes.Repeat([]byte{'a'}, n)
		offsets := order(data)
		cuts := make([]int, n)
		for i := range cuts {
			cuts[i] = i + 1
		}
		for _, capacity := range []int{0, max(0, n-1), n, max(0, 2*n-1), 2 * n, 2*n + 1} {
			for oldWidth := 0; oldWidth <= 2; oldWidth++ {
				if oldWidth == 0 && capacity != 0 {
					continue
				}
				for _, threshold := range []int{max(0, n-1), n, n + 1} {
					boundaries = append(boundaries, newFixture(data, offsets, cuts, capacity/2, capacity, oldWidth, threshold))
				}
			}
		}
	}
	compare("boundaries", boundaries)
	const bigN = 9000
	data := bytes.Repeat([]byte{'z'}, bigN)
	offsets := make([]int, bigN)
	for i := range offsets {
		offsets[i] = bigN - 1 - i
	}
	compare("large chunks", []fixture{
		newFixture(data, offsets, []int{8187, bigN}, 0, 0, 0, math.MaxInt32),
		newFixture(data, offsets, []int{8187, bigN}, bigN, bigN, 2, bigN-1),
	})
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			cases := make([]fixture, 5000)
			for i := range cases {
				n := rng.Intn(33)
				data := make([]byte, n)
				_, err := rng.Read(data)
				must(err)
				var cuts []int
				for start := 0; start < n; {
					start += 1 + rng.Intn(n-start)
					cuts = append(cuts, start)
				}
				capacity := rng.Intn(2*n + 4)
				cases[i] = newFixture(data, order(data), cuts, rng.Intn(capacity+1), capacity, 1+rng.Intn(2), rng.Intn(n+3))
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), cases)
		}
	}
	must(out.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_SUFFIXARRAY_INDEX_READ", file.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanIndexRead", "difftest/index/suffixarray/index-read/testdata/index_read_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
