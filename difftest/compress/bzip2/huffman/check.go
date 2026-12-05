package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"slices"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type symbolCode struct {
	Word   uint32
	Symbol int
}

type testCase struct {
	Mode, Depth int
	Lengths     []byte
	Codes       []symbolCode
	Word        uint32
	Want        string
}

// canonical assigns codes shortest-first, then reflects each code bit
// to match the bzip2 ordering.
func canonical(lengths []byte) []symbolCode {
	order := make([]int, len(lengths))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return int(lengths[a]) - int(lengths[b]) })
	codes := make([]symbolCode, len(lengths))
	var word uint32
	var prior byte
	for _, symbol := range order {
		size := lengths[symbol]
		word <<= size - prior
		mask := uint32(1)<<size - 1
		codes[symbol] = symbolCode{word ^ mask, symbol}
		word++
		prior = size
	}
	return codes
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d", tc.Mode, tc.Word, tc.Depth)
		for _, length := range tc.Lengths {
			fmt.Fprintf(&input, " %d", length)
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
	}
	valid := func(lengths []byte, symbol int) {
		codes := canonical(lengths)
		depth := int(lengths[symbol])
		add(testCase{Lengths: lengths, Depth: depth, Word: codes[symbol].Word ^ (uint32(1)<<depth - 1), Codes: codes, Want: fmt.Sprintf("%d|%d", symbol, depth)})
	}
	add(testCase{Mode: 1, Want: "empty Huffman tree"})
	add(testCase{Mode: 2, Want: "equal symbols in Huffman tree"})
	add(testCase{Want: "too few symbols"})
	for _, lengths := range [][]byte{{1, 1}, {1, 2, 2}, {3, 3, 2, 3, 2, 3}} {
		for symbol := range lengths {
			valid(lengths, symbol)
		}
	}
	deep := make([]byte, 33)
	for i := range deep {
		deep[i] = byte(min(i+1, 32))
	}
	valid(deep, 31)
	valid(deep, 32)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			lengths := []byte{1, 1}
			for range random.IntN(10) {
				index := random.IntN(len(lengths))
				lengths[index]++
				lengths = append(lengths, lengths[index])
			}
			random.Shuffle(len(lengths), func(i, j int) { lengths[i], lengths[j] = lengths[j], lengths[i] })
			valid(lengths, random.IntN(len(lengths)))
		}
	}
	for i, got := range check.LeanRows("godiff-bzip2-huffman", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	file, err := os.CreateTemp("", "golean-bzip2-huffman-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := json.NewEncoder(file).Encode(cases)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_BZIP2_HUFFMAN_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/compress/bzip2/huffman/testdata/huffman_test.go"
	if err := check.TestInPackage("compress/bzip2", "TestGoLeanHuffman", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched bzip2 Huffman checks on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
