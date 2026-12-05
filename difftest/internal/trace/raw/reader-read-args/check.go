package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Input  []byte
	Count  int
	Values []uint64
	Rest   []byte
	Error  string
}

func spec(input []byte, count int) testCase {
	tc := testCase{Input: input, Count: count}
	r := bytes.NewReader(input)
	for range count {
		value, err := binary.ReadUvarint(r)
		switch err {
		case nil:
			tc.Values = append(tc.Values, value)
			continue
		case io.EOF:
			tc.Error = "eof"
		case io.ErrUnexpectedEOF:
			tc.Error = "truncated"
		default:
			tc.Error = "overflow"
		}
		tc.Values = nil
		break
	}
	tc.Rest = input[len(input)-r.Len():]
	return tc
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(count int, data []byte) {
		fmt.Fprint(&input, count)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, spec(data, count))
	}
	for _, data := range [][]byte{nil, {0}, {128}, {128, 0}, {255, 1, 0}, bytes.Repeat([]byte{128}, 11), append(bytes.Repeat([]byte{128}, 9), 2, 0), binary.AppendUvarint(nil, ^uint64(0))} {
		for _, count := range []int{-1, 0, 1, 2, 8} {
			add(count, data)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var data []byte
			if random.IntN(2) == 0 {
				for range random.IntN(9) {
					data = binary.AppendUvarint(data, random.Uint64()>>random.IntN(64))
				}
			} else {
				data = make([]byte, random.IntN(24))
				for i := range data {
					data[i] = byte(random.Uint32())
				}
			}
			add(random.IntN(11)-2, data)
		}
	}
	for i, got := range check.LeanRows("godiff-trace-raw-reader-read-args", len(cases), &input) {
		tc := cases[i]
		var outcome strings.Builder
		if tc.Error != "" {
			outcome.WriteString(tc.Error)
		} else {
			outcome.WriteString("ok")
			for _, value := range tc.Values {
				fmt.Fprintf(&outcome, ",%d", value)
			}
		}
		fields := make([]string, len(tc.Rest))
		for j, b := range tc.Rest {
			fields[j] = strconv.Itoa(int(b))
		}
		if want := outcome.String() + "|" + strings.Join(fields, ","); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, tc, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-trace-reader-read-args-")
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
	if err := os.Setenv("GOLEAN_TRACE_BINARY_ARGS_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/raw/reader-read-args/testdata/reader_read_args_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanReaderReadArgs", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched binary readArgs on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
