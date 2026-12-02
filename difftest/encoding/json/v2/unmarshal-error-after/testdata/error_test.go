package json

import (
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestGoLeanUnmarshalErrorAfter(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_UNMARSHAL_ERROR_AFTER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Array, Offset, Legacy, Cause int
		Input, Value, Expected       string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 96 {
		t.Fatalf("got %d cases, want 96", len(rows))
	}
	wrapped := fmt.Errorf("wrapped: %w", io.EOF)
	causes := []error{io.EOF, wrapped}
	for _, row := range rows {
		input := row.Input
		if row.Array == 1 {
			input += "]"
		}
		d := jsontext.NewDecoder(strings.NewReader(input))
		if row.Legacy == 1 {
			d.Options().(*jsonopts.Struct).Flags.Set(jsonflags.ReportErrorsWithLegacySemantics | 1)
		}
		for range row.Array * 2 {
			if _, err := d.ReadToken(); err != nil {
				t.Fatal(err)
			}
		}
		value, err := d.ReadValue()
		if err != nil || string(value) != row.Value {
			t.Fatalf("row %+v: value %q, error %v", row, value, err)
		}
		got := newUnmarshalErrorAfter(d, reflect.TypeFor[bool](), causes[row.Cause])
		diagnostic, ok := got.(*SemanticError)
		if !ok || diagnostic.action != "unmarshal" || diagnostic.GoType != reflect.TypeFor[bool]() {
			t.Fatalf("row %+v: unexpected error %#v", row, got)
		}
		var cause string
		switch diagnostic.Err {
		case io.ErrUnexpectedEOF:
			cause = "unexpected"
		case wrapped:
			cause = "wrapped"
		default:
			t.Fatalf("row %+v: wrong cause %v", row, diagnostic.Err)
		}
		result := fmt.Sprintf("%d|%s|%d|%s", diagnostic.ByteOffset, diagnostic.JSONPointer, byte(diagnostic.JSONKind), cause)
		if result != row.Expected || d.InputOffset() != int64(row.Offset) {
			t.Fatalf("row %+v: result %q, committed offset %d", row, result, d.InputOffset())
		}
	}
	t.Logf("%d newUnmarshalErrorAfter cases passed", len(rows))
}
