package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Symbols []byte
	Index   int
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(symbols []byte, index int) {
		nilSlice := 0
		if symbols == nil {
			nilSlice = 1
		}
		fmt.Fprintf(&input, "%d %d", index, nilSlice)
		for _, symbol := range symbols {
			fmt.Fprintf(&input, " %d", symbol)
		}
		fmt.Fprintln(&input)
		cases = append(cases, testCase{symbols, index})
	}
	for _, size := range []int{0, 1, 2, 255, 256, 257} {
		symbols := make([]byte, size)
		for i := range symbols {
			symbols[i] = byte(i)
		}
		for index := -1; index <= size; index++ {
			add(symbols, index)
		}
	}
	add(nil, math.MinInt)
	add(nil, math.MaxInt)
	add(nil, 0)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			symbols := make([]byte, random.IntN(33))
			for i := range symbols {
				symbols[i] = byte(random.Uint32())
			}
			add(symbols, random.IntN(len(symbols)+2)-1)
		}
	}
	render := func(symbols []byte) string {
		values := make([]string, len(symbols))
		for i, value := range symbols {
			values[i] = strconv.Itoa(int(value))
		}
		return strings.Join(values, ",")
	}
	for i, got := range check.LeanRows("godiff-bzip2-mtf-decode", len(cases), &input) {
		tc := cases[i]
		var want bytes.Buffer
		if tc.Index < 0 || tc.Index >= len(tc.Symbols) {
			want.WriteString("panic")
		} else {
			value := tc.Symbols[tc.Index]
			fmt.Fprintf(&want, "%d %d", value, value)
			for index, symbol := range tc.Symbols {
				if index != tc.Index {
					fmt.Fprintf(&want, " %d", symbol)
				}
			}
		}
		first, constructor, initialized := "panic", "panic", "panic"
		if len(tc.Symbols) > 0 {
			first = strconv.Itoa(int(tc.Symbols[0]))
		}
		if tc.Symbols == nil {
			constructor = "nil"
		} else if len(tc.Symbols) <= 256 {
			constructor = render(tc.Symbols)
		}
		if tc.Index >= 0 && tc.Index <= 256 {
			symbols := make([]byte, tc.Index)
			for j := range symbols {
				symbols[j] = byte(j)
			}
			initialized = render(symbols)
		}
		expected := strings.Join([]string{want.String(), first, constructor, initialized}, "|")
		if got != expected {
			return fmt.Errorf("case %d: got %q, want %q", i, got, expected)
		}
	}
	file, err := os.CreateTemp("", "golean-bzip2-mtf-*.json")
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
	if err := os.Setenv("GOLEAN_BZIP2_MTF_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/compress/bzip2/mtf-decode/testdata/mtf_decode_test.go"
	if err := check.TestInPackage("compress/bzip2", "TestGoLeanMTFDecode", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched move-to-front decoding on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
