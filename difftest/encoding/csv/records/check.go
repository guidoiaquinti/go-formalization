package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Data           []byte
	Comma, Comment rune
	Trim, Lazy     bool
	Expected       int
}

func render(record []string) string {
	fields := make([]string, len(record))
	for i, field := range record {
		data := []byte(field)
		parts := make([]string, len(data))
		for j, b := range data {
			parts[j] = strconv.Itoa(int(b))
		}
		fields[i] = "[" + strings.Join(parts, ",") + "]"
	}
	return strings.Join(fields, ";")
}

func status(err error) string {
	switch {
	case err == nil:
		return "ok"
	case err == io.EOF:
		return "EOF"
	case err.Error() == "csv: invalid field or comment delimiter":
		return "delimiter"
	}
	var parse *csv.ParseError
	if errors.As(err, &parse) {
		kind := map[error]string{csv.ErrBareQuote: "bare", csv.ErrQuote: "quote", csv.ErrFieldCount: "count"}[parse.Err]
		return fmt.Sprintf("%s:%d:%d:%d", kind, parse.StartLine, parse.Line, parse.Column)
	}
	return err.Error()
}

func reader(tc testCase) *csv.Reader {
	r := csv.NewReader(bytes.NewReader(tc.Data))
	r.Comma, r.Comment, r.TrimLeadingSpace, r.LazyQuotes, r.FieldsPerRecord = tc.Comma, tc.Comment, tc.Trim, tc.Lazy, tc.Expected
	return r
}

func observe(tc testCase) string {
	r := reader(tc)
	record, err := r.Read()
	positions := make([]string, len(record))
	for i := range record {
		line, col := r.FieldPos(i)
		positions[i] = fmt.Sprintf("%d:%d", line, col)
	}
	all, allErr := reader(tc).ReadAll()
	rows := make([]string, len(all))
	for i, row := range all {
		rows[i] = render(row)
	}
	return fmt.Sprintf("%s|%s|%s|%d|%d|%s|%s", render(record), strings.Join(positions, ","), status(err), r.InputOffset(), r.FieldsPerRecord, status(allErr), strings.Join(rows, "/"))
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	bit := func(flag bool) int {
		if flag {
			return 1
		}
		return 0
	}
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d", tc.Comma, tc.Comment, bit(tc.Trim), bit(tc.Lazy), tc.Expected)
		for _, b := range tc.Data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
	}
	for _, data := range []string{"", "a,b\n", "#skip\r\n\n\"hello\r\nworld\",x\n", ",\n", "\u2003λ\tλ", "\"x\"junk", "a\"b", "\"", "\"x\n", "\"\r\n\"\n", "a,b\nc\n", "\xff,λ"} {
		for _, comma := range []rune{',', 'λ', '\n'} {
			for _, options := range []int{0, 1, 2, 3} {
				add(testCase{Data: []byte(data), Comma: comma, Comment: '#', Trim: options&1 != 0, Lazy: options&2 != 0})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var data []byte
			for range random.IntN(21) {
				token := []string{"a", ",", "\r", "\n", "#", " ", "\"", "λ", "\xff"}[random.IntN(9)]
				data = append(data, token...)
			}
			add(testCase{Data: data, Comma: []rune{',', 'λ'}[random.IntN(2)], Comment: []rune{0, '#', 'λ'}[random.IntN(3)], Trim: random.IntN(2) != 0, Lazy: random.IntN(2) != 0, Expected: random.IntN(5) - 1})
		}
	}
	for i, got := range check.LeanRows("godiff-csv-records", len(cases), &input) {
		if want := observe(cases[i]); got != want {
			return fmt.Errorf("case %d %+v: bytes %q, Lean returned %q, Go returned %q", i, cases[i], cases[i].Data, got, want)
		}
	}
	file, err := os.CreateTemp("", "golean-csv-records-*.json")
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
	if err := os.Setenv("GOLEAN_CSV_RECORD_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/encoding/csv/records/testdata/records_test.go"
	if err := check.TestInPackage("encoding/csv", "TestGoLeanCSVRecords", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched CSV reader records, positions and errors on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
