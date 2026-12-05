package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/bits"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Data    []byte
	Initial uint32
	Want    string
}

type bitWriter struct {
	data   []byte
	offset int
}

func (w *bitWriter) append(value uint32, width int) {
	for bit := width - 1; bit >= 0; bit-- {
		if w.offset == 0 {
			w.data = append(w.data, 0)
		}
		w.data[len(w.data)-1] |= byte(value>>bit&1) << (7 - w.offset)
		w.offset = (w.offset + 1) % 8
	}
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(kind int, initial, checksum, origin uint32, group, symbol, trees, length int) {
		var block bitWriter
		block.append(checksum, 32)
		detail := "Huffman length out of range"
		switch kind {
		case 0:
			detail = "deprecated randomized files"
		case 1:
			detail = "no symbols in input"
		case 2:
			detail = "invalid number of Huffman trees"
		case 3:
			detail = "tree index too large"
		}
		if kind == 0 {
			block.append(1, 1)
		} else {
			block.append(0, 1)
			block.append(origin, 24)
			block.append(1<<uint(15-group), 16)
			if kind == 1 {
				block.append(0, 16)
			} else {
				block.append(1<<uint(15-symbol), 16)
				block.append(uint32(trees), 3)
				if kind >= 3 {
					block.append(2, 15)
					block.append(0, 1)
					if kind == 3 {
						block.append((1<<uint(trees))-1, trees)
					}
					block.append(0, 1)
					block.append(uint32(length), 5)
				}
			}
		}
		fmt.Fprint(&input, initial)
		for _, b := range block.data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, testCase{block.data, initial, fmt.Sprintf("%d|0|%d|%s", checksum, bits.RotateLeft32(initial, 1)^checksum, detail)})
	}
	for kind := range 5 {
		trees := 2
		if kind == 2 {
			trees = 7
		}
		add(kind, 0x80000000, 0xffffffff, 0xffffff, 15, 15, trees, 0)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			kind := random.IntN(5)
			trees := 2 + random.IntN(5)
			if kind == 2 {
				trees = []int{0, 1, 7}[random.IntN(3)]
			}
			length := []int{0, 21, 31}[random.IntN(3)]
			add(kind, random.Uint32(), random.Uint32(), random.Uint32()&0xffffff, random.IntN(16), random.IntN(16), trees, length)
		}
	}
	for i, got := range check.LeanRows("godiff-bzip2-read-block", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	file, err := os.CreateTemp("", "golean-bzip2-read-block-*.json")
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
	if err := os.Setenv("GOLEAN_BZIP2_READ_BLOCK_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/compress/bzip2/read-block/testdata/read_block_test.go"
	if err := check.TestInPackage("compress/bzip2", "TestGoLeanReadBlock", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched bzip2 block prelude on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
