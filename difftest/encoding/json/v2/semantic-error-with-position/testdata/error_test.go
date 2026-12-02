package json

import (
	"bytes"
	"encoding/gob"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestGoLeanSemanticErrorWithPosition(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SEMANTIC_ERROR_WITH_POSITION"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Mode, Cause int
		Expected    string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 16 {
		t.Fatalf("got %d cases, want 16", len(rows))
	}
	wrapped := fmt.Errorf("wrapped: %w", io.EOF)
	for _, row := range rows {
		var c coder
		if row.Mode == 0 {
			e := jsontext.NewEncoder(new(bytes.Buffer))
			for _, tok := range []jsontext.Token{jsontext.BeginArray, jsontext.Null} {
				if err := e.WriteToken(tok); err != nil {
					t.Fatal(err)
				}
			}
			c = e
		} else {
			d := jsontext.NewDecoder(strings.NewReader("[null, true, false]"))
			count := 2
			if row.Mode >= 2 {
				count++
			}
			for range count {
				if _, err := d.ReadToken(); err != nil {
					t.Fatal(err)
				}
			}
			if row.Mode == 3 {
				d.PeekKind()
			}
			c = d
		}
		input := error(io.EOF)
		var existing *SemanticError
		switch row.Cause {
		case 1:
			input = wrapped
		case 2:
			existing = &SemanticError{Err: io.EOF}
		case 3:
			existing = &SemanticError{action: "preserved", GoType: reflect.TypeFor[string](),
				ByteOffset: 99, JSONPointer: "/x", Err: io.EOF}
		}
		if existing != nil {
			input = existing
		}
		got := newSemanticErrorWithPosition(c, reflect.TypeFor[bool](), 2, 1, input)
		diagnostic, ok := got.(*SemanticError)
		if !ok || (existing != nil && diagnostic != existing) {
			t.Fatalf("row %+v: wrong error identity %v", row, got)
		}
		label := "unexpected"
		if diagnostic.Err == wrapped {
			label = "wrapped"
		} else if diagnostic.Err != io.ErrUnexpectedEOF {
			t.Fatalf("row %+v: wrong cause %v", row, diagnostic.Err)
		}
		result := fmt.Sprintf("%s|%v|%d|%s|%s", diagnostic.action, diagnostic.GoType,
			diagnostic.ByteOffset, diagnostic.JSONPointer, label)
		if result != row.Expected {
			t.Fatalf("row %+v: got %q", row, result)
		}
	}
	t.Logf("%d newSemanticErrorWithPosition cases passed", len(rows))
}
