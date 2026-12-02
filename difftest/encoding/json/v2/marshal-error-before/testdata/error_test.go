package json

import (
	"bytes"
	"encoding/gob"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
)

func TestGoLeanMarshalErrorBefore(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MARSHAL_ERROR_BEFORE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Count, Offset, Comma, Multiline, Cause int
		Expected                               string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 64 {
		t.Fatalf("got %d cases, want 64", len(rows))
	}
	wrapped := fmt.Errorf("wrapped: %w", io.EOF)
	ordinary := errors.New("ordinary")
	causes := []error{nil, io.EOF, wrapped, ordinary}
	for _, row := range rows {
		e := jsontext.NewEncoder(new(bytes.Buffer), jsontext.WithIndent("  "),
			jsontext.WithIndentPrefix("\t"), jsontext.Multiline(row.Multiline == 1),
			jsontext.SpaceAfterComma(row.Comma == 1))
		write := func(tok jsontext.Token) {
			if err := e.WriteToken(tok); err != nil {
				t.Fatal(err)
			}
		}
		if row.Count >= 0 {
			write(jsontext.BeginArray)
			for range row.Count {
				write(jsontext.Null)
			}
		}
		got := newMarshalErrorBefore(e, reflect.TypeFor[bool](), causes[row.Cause])
		diagnostic, ok := got.(*SemanticError)
		if !ok || diagnostic.action != "marshal" || diagnostic.GoType != reflect.TypeFor[bool]() {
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
		result := fmt.Sprintf("%d|%s|%s", diagnostic.ByteOffset, diagnostic.JSONPointer, cause)
		if result != row.Expected || e.OutputOffset() != int64(row.Offset) {
			t.Fatalf("row %+v: result %q, committed offset %d", row, result, e.OutputOffset())
		}
	}
	t.Logf("%d newMarshalErrorBefore cases passed", len(rows))
}
