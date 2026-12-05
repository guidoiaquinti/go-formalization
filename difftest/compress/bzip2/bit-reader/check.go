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
	Data   []byte
	Ops    []int
	Direct bool
	Want   string
}

// spec maintains the unread bit queue and models the register losing its
// oldest bits if a refill takes its valid-bit count beyond 64.
func spec(tc testCase) string {
	waiting := make([]uint64, 0, 80)
	offset := 0
	sticky := false
	rows := []string{fmt.Sprintf("0:%t", tc.Direct)}
	for _, op := range tc.Ops {
		width := op
		if op == -1 {
			width = 1
		} else if op < -1 {
			width = -op - 2
		}
		for len(waiting) < width && offset < len(tc.Data) {
			for bit := 7; bit >= 0; bit-- {
				waiting = append(waiting, uint64(tc.Data[offset]>>bit&1))
			}
			offset++
		}
		var value uint64
		if len(waiting) < width {
			sticky = true
		} else {
			for i := max(0, len(waiting)-64); i < width; i++ {
				value |= waiting[i] << (width - 1 - i)
			}
			waiting = waiting[width:]
		}
		result := strconv.FormatUint(value, 10)
		if op < -1 {
			result = strconv.Itoa(int(value))
		}
		if sticky {
			result += ":eof"
		} else {
			result += ":ok"
		}
		rows = append(rows, result)
	}
	return strings.Join(rows, "|")
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		direct := 0
		if tc.Direct {
			direct = 1
		}
		fmt.Fprintf(&input, "%d %d %d", direct, strconv.IntSize, len(tc.Data))
		for _, b := range tc.Data {
			fmt.Fprintf(&input, " %d", b)
		}
		for _, operation := range tc.Ops {
			fmt.Fprintf(&input, " %d", operation)
		}
		fmt.Fprintln(&input)
		tc.Want = spec(tc)
		cases = append(cases, tc)
	}
	for _, direct := range []bool{false, true} {
		for _, size := range []int{0, 1, 8, 9, 10} {
			for _, width := range []int{0, 1, 7, 8, 9, 31, 32, 63, 64, 65, 72} {
				add(testCase{Data: bytes.Repeat([]byte{0xbd}, size), Ops: []int{3, width, -1, -2 - width, 0, 1}, Direct: direct})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			tc := testCase{Data: make([]byte, random.IntN(26)), Ops: make([]int, 6), Direct: random.IntN(2) == 1}
			for i := range tc.Data {
				tc.Data[i] = byte(random.Uint32())
			}
			for i := range tc.Ops {
				tc.Ops[i] = random.IntN(147) - 74
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-bzip2-bit-reader", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	file, err := os.CreateTemp("", "golean-bzip2-bit-reader-*.json")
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
	if err := os.Setenv("GOLEAN_BZIP2_BIT_READER_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/compress/bzip2/bit-reader/testdata/bit_reader_test.go"
	if err := check.TestInPackage("compress/bzip2", "TestGoLeanBitReader", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched bzip2 bit readers on %d operation sequences\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
