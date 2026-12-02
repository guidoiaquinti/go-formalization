package json

import (
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestGoLeanUnmarshalErrorBefore(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_UNMARSHAL_ERROR_BEFORE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Count, Offset, Legacy, Cause int
		Input, Value, Expected       string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 144 {
		t.Fatalf("got %d cases, want 144", len(rows))
	}
	wrapped := fmt.Errorf("wrapped: %w", io.EOF)
	ordinary := errors.New("ordinary")
	causes := []error{nil, io.EOF, wrapped, ordinary}
	for _, row := range rows {
		d := jsontext.NewDecoder(strings.NewReader(row.Input))
		if row.Legacy == 1 {
			d.Options().(*jsonopts.Struct).Flags.Set(jsonflags.ReportErrorsWithLegacySemantics | 1)
		}
		for range row.Count + 1 {
			if _, err := d.ReadToken(); err != nil {
				t.Fatal(err)
			}
		}
		got := newUnmarshalErrorBefore(d, reflect.TypeFor[bool](), causes[row.Cause])
		diagnostic, ok := got.(*SemanticError)
		if !ok || diagnostic.action != "unmarshal" || diagnostic.GoType != reflect.TypeFor[bool]() {
			t.Fatalf("row %+v: unexpected error %#v", row, got)
		}
		var cause string
		switch diagnostic.Err {
		case nil:
			cause = "nil"
		case io.ErrUnexpectedEOF:
			cause = "unexpected"
		case wrapped:
			cause = "wrapped"
		case ordinary:
			cause = "ordinary"
		default:
			t.Fatalf("row %+v: wrong cause %v", row, diagnostic.Err)
		}
		result := fmt.Sprintf("%d|%s|%d|%s", diagnostic.ByteOffset, diagnostic.JSONPointer, byte(diagnostic.JSONKind), cause)
		if result != row.Expected || d.InputOffset() != int64(row.Offset) {
			t.Fatalf("row %+v: result %q, committed offset %d", row, result, d.InputOffset())
		}
		if next, err := d.ReadValue(); err != nil || string(next) != row.Value {
			t.Fatalf("row %+v: next value %q, error %v", row, next, err)
		}
	}
	t.Logf("%d newUnmarshalErrorBefore cases passed", len(rows))
}
