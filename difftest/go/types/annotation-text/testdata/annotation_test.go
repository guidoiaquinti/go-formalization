package types

import (
	"encoding/gob"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanAnnotationText(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ANNOTATION_TEXT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	var count int
	if err := dec.Decode(&count); err != nil || count <= 0 {
		t.Fatalf("invalid row count %d: %v", count, err)
	}
	for i := range count {
		var row struct {
			Subscript bool
			Value     uint64
			Text      string
			Want      string
		}
		if err := dec.Decode(&row); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		var result string
		if row.Subscript {
			result = subscript(row.Value)
		} else {
			result = stripAnnotations(row.Text)
		}
		parts := make([]string, len(result))
		for j, b := range []byte(result) {
			parts[j] = strconv.Itoa(int(b))
		}
		if actual := strings.Join(parts, ","); actual != row.Want {
			t.Fatalf("row %d (subscript=%t, value=%d, text=%q): Go bytes %q, Lean %q",
				i, row.Subscript, row.Value, row.Text, actual, row.Want)
		}
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}
