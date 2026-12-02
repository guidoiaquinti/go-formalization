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

func TestGoLeanUnmarshalErrorAfterSkipping(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_UNMARSHAL_ERROR_AFTER_SKIPPING"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input, Expected, Next string
		Count                 int
		Legacy                bool
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 10 {
		t.Fatalf("got %d cases, want 10", len(rows))
	}
	for _, row := range rows {
		d := jsontext.NewDecoder(strings.NewReader(row.Input))
		if row.Legacy {
			d.Options().(*jsonopts.Struct).Flags.Set(jsonflags.ReportErrorsWithLegacySemantics | 1)
		}
		for range row.Count {
			if _, err := d.ReadToken(); err != nil {
				t.Fatal(err)
			}
		}
		err := newUnmarshalErrorAfterWithSkipping(d, reflect.TypeFor[bool](), io.EOF)
		var got string
		var syntax *jsontext.SyntacticError
		switch e := err.(type) {
		case *SemanticError:
			if e.GoType != reflect.TypeFor[bool]() || e.action != "unmarshal" || e.Err != io.ErrUnexpectedEOF {
				t.Fatalf("row %+v: incorrect semantic error %#v", row, e)
			}
			got = fmt.Sprintf("%d|%s|%d|unexpected|%d", e.ByteOffset, e.JSONPointer, byte(e.JSONKind), d.InputOffset())
		default:
			if !errors.As(err, &syntax) {
				t.Fatalf("row %+v: unexpected error %v", row, err)
			}
			got = fmt.Sprintf("syntax|%d", d.InputOffset())
		}
		if got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
		if row.Next != "" {
			next, err := d.ReadValue()
			if err != nil || string(next) != row.Next {
				t.Fatalf("row %+v: next value %q, error %v", row, next, err)
			}
		}
	}
	t.Logf("%d newUnmarshalErrorAfterWithSkipping cases passed", len(rows))
}
