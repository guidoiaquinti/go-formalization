package jsontext

import (
	"bytes"
	"encoding/gob"
	"io"
	"os"
	"testing"
)

func TestGoLeanValueIsValid(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_VALUE_IS_VALID"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input                 string
		Duplicate, UTF8, Want bool
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60040 {
		t.Fatalf("got %d fixtures", len(rows))
	}
	for i, r := range rows {
		v := Value(r.Input)
		opts := []Options{AllowDuplicateNames(r.Duplicate), AllowInvalidUTF8(r.UTF8)}
		d := getBufferedDecoder(v, opts...)
		_, valueErr := d.ReadValue()
		_, nextErr := d.ReadToken()
		putBufferedDecoder(d)
		readValid := valueErr == nil && nextErr == io.EOF
		if readValid != r.Want {
			t.Fatalf("row %d: unexpected read outcomes (%v, %v) for %q", i, valueErr, nextErr, r.Input)
		}
		got := v.IsValid(opts...)
		if got != r.Want || !bytes.Equal(v, []byte(r.Input)) {
			t.Fatalf("row %d: input %q, duplicate=%t invalidUTF8=%t: got %t, want %t", i, r.Input, r.Duplicate, r.UTF8, got, r.Want)
		}
	}
	t.Logf("%d cases passed", len(rows))
}
