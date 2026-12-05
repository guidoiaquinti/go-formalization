package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Data []byte
	Ops  []int
	Want string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(data []byte, ops []int) {
		fmt.Fprint(&input, len(data))
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		for _, op := range ops {
			fmt.Fprintf(&input, " %d", op)
		}
		fmt.Fprintln(&input)
		cases = append(cases, testCase{Data: data, Ops: ops})
	}
	for _, data := range [][]byte{nil, {0}, {1, 4, 0}, {2, 4, 5, 0}, {1, 4, 1, 7, 0}, {2, 4}, {3, 0, 0}, {0, 8, 7},
		append(append([]byte{255}, bytes.Repeat([]byte{7}, 255)...), 0)} {
		for _, ops := range [][]int{{-3}, {0, -1, -3}, {-2, 1, -3}, {255, -3}, {-1, -1, 0, -3}} {
			add(data, ops)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var data []byte
			for range random.IntN(5) {
				size := 1 + random.IntN(8)
				data = append(data, byte(size))
				for range size {
					data = append(data, byte(random.Uint32()))
				}
			}
			data = append(data, 0, byte(random.Uint32()))
			if random.IntN(2) == 0 {
				data = data[:random.IntN(len(data)+1)]
			}
			ops := make([]int, 0, 6)
			for range random.IntN(6) {
				ops = append(ops, random.IntN(9)-2)
			}
			add(data, append(ops, -3))
		}
	}
	for i, got := range check.LeanRows("godiff-gif-block-reader", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-gif-block-reader-*.json")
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
	if err := os.Setenv("GOLEAN_GIF_BLOCK_READER_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/gif/block-reader/testdata/block_reader_test.go"
	if err := check.TestInPackage("image/gif", "TestGoLeanGIFBlockReader", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched GIF block reader state and errors on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
