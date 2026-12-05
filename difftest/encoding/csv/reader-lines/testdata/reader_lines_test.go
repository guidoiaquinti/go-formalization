package csv

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanCSVReaderLines(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CSV_READER_LINES_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Data                      []byte
		Start, Line, Column, Kind int
		Want                      string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		cause := []error{ErrFieldCount, ErrBareQuote, nil}[tc.Kind]
		parse := &ParseError{StartLine: tc.Start, Line: tc.Line, Column: tc.Column, Err: cause}
		if parse.Unwrap() != cause {
			t.Fatalf("case %d: Unwrap changed error identity", i)
		}
		source := bytes.NewReader(tc.Data)
		r := NewReader(source)
		if r.InputOffset() != 0 || r.numLine != 0 || r.Comment != 0 || r.FieldsPerRecord != 0 ||
			r.LazyQuotes || r.TrimLeadingSpace || r.ReuseRecord || source.Len() != len(tc.Data) {
			t.Fatalf("case %d: unexpected initial reader state", i)
		}
		rows := []string{strconv.Itoa(int(r.Comma)), parse.Error(), fmt.Sprint(parse.Unwrap())}
		for range 4 {
			line, err := r.readLine()
			if err != nil && err != io.EOF {
				t.Fatalf("case %d: %v", i, err)
			}
			fields := make([]string, len(line))
			for j, b := range line {
				fields[j] = strconv.Itoa(int(b))
			}
			rows = append(rows, fmt.Sprintf("%s:%t:%d:%d", strings.Join(fields, ","), err == io.EOF, r.numLine, r.InputOffset()))
		}
		if got := strings.Join(rows, "|"); got != tc.Want {
			t.Fatalf("case %d: got %q, want %q", i, got, tc.Want)
		}
	}
}
