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
	Input   []byte
	Payload []byte
	Rest    []byte
	Error   string
}

func spec(input []byte) testCase {
	tc := testCase{Input: input}
	r := bytes.NewReader(input)
	size, err := binary.ReadUvarint(r)
	switch err {
	case nil:
		count := max(int(size), 0)
		tail := input[len(input)-r.Len():]
		if count > len(tail) {
			tc.Error = "eof"
		} else {
			tc.Payload = tail[:count]
			tc.Rest = tail[count:]
		}
		return tc
	case io.EOF:
		tc.Error = "eof"
	case io.ErrUnexpectedEOF:
		tc.Error = "truncated"
	default:
		tc.Error = "overflow"
	}
	tc.Rest = input[len(input)-r.Len():]
	return tc
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(data []byte) {
		fmt.Fprint(&input, strconv.IntSize)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, spec(data))
	}
	for _, data := range [][]byte{nil, {0}, {0, 7}, {1}, {1, 0, 7}, {2, 0}, {128}, {128, 0, 7}, bytes.Repeat([]byte{128}, 11), append(bytes.Repeat([]byte{128}, 9), 2, 0)} {
		add(data)
	}
	for _, size := range []uint64{127, 128, 1 << 31, 1 << 32, 1 << 63, ^uint64(0)} {
		add(append(binary.AppendUvarint(nil, size), 1, 2, 3))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			part := make([]byte, random.IntN(33))
			for i := range part {
				part[i] = byte(random.Uint32())
			}
			switch random.IntN(4) {
			case 0:
				add(part)
			case 1:
				add(append(binary.AppendUvarint(nil, random.Uint64()), part...))
			default:
				add(append(binary.AppendUvarint(nil, uint64(random.IntN(36))), part...))
			}
		}
	}
	for i, got := range check.LeanRows("godiff-trace-raw-reader-read-data", len(cases), &input) {
		tc := cases[i]
		var outcome strings.Builder
		if tc.Error != "" {
			outcome.WriteString(tc.Error)
		} else {
			outcome.WriteString("ok")
			for _, value := range tc.Payload {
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
	dir, err := os.MkdirTemp("", "golean-trace-reader-read-data-")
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
	if err := os.Setenv("GOLEAN_TRACE_BINARY_DATA_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/raw/reader-read-data/testdata/reader_read_data_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanReaderReadData", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched binary readData on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
