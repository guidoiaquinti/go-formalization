package types

import (
	"encoding/gob"
	"io"
	"os"
	"strconv"
	"testing"
	"unicode"
)

func TestGoLeanValidName(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_VALID_NAME"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	var count int
	if err := dec.Decode(&count); err != nil || count <= 0 {
		t.Fatalf("invalid row count %d: %v", count, err)
	}
	wantScalars, wantStrings := int(unicode.MaxRune)+1-0x800, 4096+30000
	if literal := os.Getenv("GOLEAN_VALID_NAME_LITERAL_COUNT"); literal != "" {
		wantScalars = 0
		wantStrings, err = strconv.Atoi(literal)
		if err != nil || wantStrings < 1 {
			t.Fatalf("invalid literal row count %q", literal)
		}
	}
	scalars, strings := 0, 0
	for i := range count {
		var r struct {
			Start, Count int
			Text         string
			ScalarBatch  bool
			Want         string
		}
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		if !r.ScalarBatch {
			strings++
			if got := strconv.FormatBool(isValidName(r.Text)); got != r.Want {
				t.Fatalf("row %d %q: native %q, Lean %q", i, r.Text, got, r.Want)
			}
			continue
		}
		if len(r.Want) != r.Count {
			t.Fatalf("row %d: wrong scalar batch count", i)
		}
		for j := range r.Count {
			value := string(rune(r.Start + j))
			got := byte('0')
			if isValidName(value) {
				got++
			}
			if isValidName("_" + value) {
				got += 2
			}
			if got != r.Want[j] {
				t.Fatalf("scalar U+%04X: native %c, Lean %c", r.Start+j, got, r.Want[j])
			}
		}
		scalars += r.Count
	}
	if scalars != wantScalars || strings != wantStrings {
		t.Fatalf("unexpected totals: scalars %d, strings %d", scalars, strings)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}
