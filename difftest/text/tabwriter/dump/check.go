package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Buffer, Want []byte
	Lines        [][]int
}

func spec(buffer []byte, lines [][]int) []byte {
	var result bytes.Buffer
	offset := 0
	for i, line := range lines {
		fmt.Fprintf(&result, "(%d) ", i)
		for _, size := range line {
			fmt.Fprintf(&result, "[%s]", buffer[offset:offset+size])
			offset += size
		}
		result.WriteByte('\n')
	}
	result.WriteByte('\n')
	return result.Bytes()
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(buffer []byte, lines [][]int) {
		input.WriteByte('0')
		for _, line := range lines {
			for _, size := range line {
				fmt.Fprintf(&input, " %d", size)
			}
			fmt.Fprint(&input, " -1")
		}
		fmt.Fprint(&input, " -2")
		for _, b := range buffer {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, testCase{buffer, spec(buffer, lines), lines})
	}
	add(nil, nil)
	add([]byte("unused"), [][]int{{}})
	add([]byte{0, 255, '[', '\n', 'x'}, [][]int{{0, 2}, {}, {2}})
	add(nil, make([][]int, 12))
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var buffer []byte
			lines := make([][]int, random.IntN(5))
			for j := range lines {
				lines[j] = make([]int, random.IntN(5))
				for k := range lines[j] {
					lines[j][k] = random.IntN(6)
					for range lines[j][k] {
						buffer = append(buffer, byte(random.Uint32()))
					}
				}
			}
			buffer = append(buffer, 'u', 'n')
			add(buffer, lines)
		}
	}
	for i, got := range check.LeanRows("godiff-tabwriter-dump", len(cases), &input) {
		tc := cases[i]
		numbers := make([]string, len(tc.Want))
		for j, b := range tc.Want {
			numbers[j] = strconv.Itoa(int(b))
		}
		if want := strings.Join(numbers, ","); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, tc, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-tabwriter-dump-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	data, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "cases.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TABWRITER_DUMP_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/text/tabwriter/dump/testdata/dump_test.go"
	if err := check.TestInPackage("text/tabwriter", "TestGoLeanDump", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched dump on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
