package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Data  []byte
	Sizes []int
	Want  string
}

type runLength struct {
	Byte  byte
	Count int
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(runs []runLength, sizes []int) {
		tc := testCase{Sizes: sizes}
		var expected []byte
		for _, run := range runs {
			expected = append(expected, bytes.Repeat([]byte{run.Byte}, run.Count)...)
			tc.Data = append(tc.Data, bytes.Repeat([]byte{run.Byte}, min(run.Count, 4))...)
			if run.Count >= 4 {
				tc.Data = append(tc.Data, byte(run.Count-4))
			}
		}
		tc.Sizes = append(tc.Sizes, len(expected), 2)
		fmt.Fprint(&input, len(tc.Data))
		for _, b := range tc.Data {
			fmt.Fprintf(&input, " %d", b)
		}
		var chunks []string
		for _, size := range tc.Sizes {
			fmt.Fprintf(&input, " %d", size)
			count := min(len(expected), size)
			numbers := make([]string, count)
			for i, b := range expected[:count] {
				numbers[i] = strconv.Itoa(int(b))
			}
			chunks = append(chunks, strings.Join(numbers, ","))
			expected = expected[count:]
		}
		fmt.Fprintln(&input)
		tc.Want = strings.Join(chunks, "|")
		cases = append(cases, tc)
	}
	for count := 1; count <= 259; count++ {
		add([]runLength{{0, count}, {255, 4}, {0, 5}}, []int{0, 3, 1, 0, 2, 4, 1})
	}
	add(nil, []int{0, 1, 0})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var runs []runLength
			for range random.IntN(7) {
				value := byte(random.Uint32())
				if len(runs) > 0 && value == runs[len(runs)-1].Byte {
					value++
				}
				runs = append(runs, runLength{value, 1 + random.IntN(12)})
			}
			add(runs, []int{random.IntN(10), 0, random.IntN(10), random.IntN(10)})
		}
	}
	for i, got := range check.LeanRows("godiff-bzip2-read-from-block", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	file, err := os.CreateTemp("", "golean-bzip2-read-from-block-*.json")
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
	if err := os.Setenv("GOLEAN_BZIP2_READ_FROM_BLOCK_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/compress/bzip2/read-from-block/testdata/read_from_block_test.go"
	if err := check.TestInPackage("compress/bzip2", "TestGoLeanReadFromBlock", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched bzip2 block output on %d chunk sequences\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
