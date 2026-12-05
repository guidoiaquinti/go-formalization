package csv

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"slices"
	"testing"
)

func TestGoLeanCSVRecords(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CSV_RECORD_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Data           []byte
		Comma, Comment rune
		Trim, Lazy     bool
		Expected       int
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		newReader := func() *Reader {
			r := NewReader(bytes.NewReader(tc.Data))
			r.Comma, r.Comment, r.TrimLeadingSpace, r.LazyQuotes, r.FieldsPerRecord = tc.Comma, tc.Comment, tc.Trim, tc.Lazy, tc.Expected
			return r
		}
		public, private := newReader(), newReader()
		dst := make([]string, 0, 20)
		got, err := private.readRecord(dst)
		want, wantErr := public.Read()
		if !slices.Equal(got, want) || !slices.Equal(private.fieldPositions, public.fieldPositions) ||
			private.InputOffset() != public.InputOffset() || private.FieldsPerRecord != public.FieldsPerRecord ||
			(err == nil) != (wantErr == nil) || (err != nil && err.Error() != wantErr.Error()) {
			t.Fatalf("case %d: private and public reader disagree", i)
		}
		if len(got) > 0 && &got[0] != &dst[:1][0] {
			t.Fatalf("case %d: private reader did not reuse destination", i)
		}
	}
	r := NewReader(bytes.NewBufferString("one,two\nthree,four\n"))
	r.ReuseRecord = true
	first, err := r.Read()
	if err != nil {
		t.Fatal(err)
	}
	second, err := r.Read()
	if err != nil || &first[0] != &second[0] {
		t.Fatal("ReuseRecord did not reuse the destination")
	}
	for _, index := range []int{-1, len(second)} {
		func() {
			defer func() {
				if recover() != "out of range index passed to FieldPos" {
					t.Fatalf("FieldPos(%d) did not panic as expected", index)
				}
			}()
			r.FieldPos(index)
		}()
	}
	if _, err := r.Read(); err != io.EOF {
		t.Fatalf("unexpected final read error %v", err)
	}
}
