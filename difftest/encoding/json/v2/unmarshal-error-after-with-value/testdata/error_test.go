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

func TestGoLeanUnmarshalErrorAfterWithValue(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_UNMARSHAL_ERROR_AFTER_WITH_VALUE"))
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
		input := row.Input + " false"
		if row.Array == 1 {
			input = row.Input + ",false]"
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
		got := newUnmarshalErrorAfterWithValue(d, reflect.TypeFor[bool](), causes[row.Cause])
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
		if diagnostic.JSONKind == '"' || diagnostic.JSONKind == '0' {
			if len(diagnostic.JSONValue) == 0 || &diagnostic.JSONValue[0] == &value[0] {
				t.Fatalf("row %+v: missing retained copy or value aliases decoder buffer", row)
			}
		} else if diagnostic.JSONValue != nil {
			t.Fatalf("row %+v: unexpected retained bytes %q", row, diagnostic.JSONValue)
		}
		if d.InputOffset() != int64(row.Offset) {
			t.Fatalf("row %+v: wrong committed offset %d", row, d.InputOffset())
		}
		if next, err := d.ReadValue(); err != nil || string(next) != "false" {
			t.Fatalf("row %+v: next value %q, error %v", row, next, err)
		}
		result := fmt.Sprintf("%d|%s|%d|%s|%s", diagnostic.ByteOffset, diagnostic.JSONPointer,
			byte(diagnostic.JSONKind), cause, string(diagnostic.JSONValue))
		if result != row.Expected {
			t.Fatalf("row %+v: result %q", row, result)
		}
	}
	t.Logf("%d newUnmarshalErrorAfterWithValue cases passed", len(rows))
}
