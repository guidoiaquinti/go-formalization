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
	Data                      []byte
	Start, Line, Column, Kind int
	Want                      string
}

func spec(tc testCase) string {
	cause := []string{"wrong number of fields", `bare " in non-quoted-field`, "<nil>"}[tc.Kind]
	message := fmt.Sprintf("record on line %d: %s", tc.Line, cause)
	if tc.Kind != 0 {
		message = fmt.Sprintf("parse error on line %d, column %d: %s", tc.Line, tc.Column, cause)
		if tc.Start != tc.Line {
			message = fmt.Sprintf("record on line %d; %s", tc.Start, message)
		}
	}
	rows := []string{"44", message, cause}
	offset := 0
	for i := 1; i <= 4; i++ {
		data := tc.Data[offset:]
		end := bytes.IndexByte(data, '\n')
		var normalized []byte
		if end >= 0 {
			offset += end + 1
			normalized = append(bytes.Clone(bytes.TrimSuffix(data[:end], []byte{'\r'})), '\n')
		} else {
			offset += len(data)
			normalized = bytes.TrimSuffix(data, []byte{'\r'})
		}
		fields := make([]string, len(normalized))
		for j, b := range normalized {
			fields[j] = strconv.Itoa(int(b))
		}
		rows = append(rows, fmt.Sprintf("%s:%t:%d:%d", strings.Join(fields, ","), len(data) == 0, i, offset))
	}
	return strings.Join(rows, "|")
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d", tc.Start, tc.Line, tc.Column, tc.Kind)
		for _, b := range tc.Data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		tc.Want = spec(tc)
		cases = append(cases, tc)
	}
	for i, data := range [][]byte{nil, []byte("\r"), []byte("\r\n\n\r"), []byte("\r\r\n"), append(bytes.Repeat([]byte{'a'}, 4095), '\r', '\n'), append(bytes.Repeat([]byte{'b'}, 8192), '\r')} {
		add(testCase{Data: data, Start: i, Line: i, Column: 1, Kind: i % 3})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			tc := testCase{Data: make([]byte, random.IntN(21)), Start: random.IntN(11) - 5, Line: random.IntN(11) - 5, Column: random.IntN(11) - 5, Kind: random.IntN(3)}
			for i := range tc.Data {
				tc.Data[i] = []byte{'\r', '\n', byte(random.Uint32())}[random.IntN(3)]
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-csv-reader-lines", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, cases[i].Want)
		}
	}
	file, err := os.CreateTemp("", "golean-csv-reader-lines-*.json")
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
	if err := os.Setenv("GOLEAN_CSV_READER_LINES_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/encoding/csv/reader-lines/testdata/reader_lines_test.go"
	if err := check.TestInPackage("encoding/csv", "TestGoLeanCSVReaderLines", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched CSV reader lines and parse errors on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
