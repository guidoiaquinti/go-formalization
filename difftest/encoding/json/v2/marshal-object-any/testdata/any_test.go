package json

import (
	"bytes"
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestGoLeanMarshalObjectAny(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MARSHAL_OBJECT_ANY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Kind, NilAsNull int
		Expected        string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 10 {
		t.Fatalf("got %d cases, want 10", len(rows))
	}
	inputs := []map[string]any{
		nil, {}, {"a": nil}, {"z": nil, "a": true, "A": false},
		{"z": 17, "b": complex(1, 2), "a": true},
	}
	for _, row := range rows {
		var out bytes.Buffer
		enc := jsontext.NewEncoder(&out)
		opts := enc.Options().(*jsonopts.Struct)
		if row.NilAsNull == 1 {
			opts.Flags.Set(jsonflags.FormatNilMapAsNull | 1)
		}
		opts.Flags.Set(jsonflags.Deterministic | 1)
		err := marshalObjectAny(enc, inputs[row.Kind], opts)
		payload := strings.TrimSuffix(out.String(), "\n")
		diagnostic := "ok"
		if err != nil {
			se, ok := err.(*SemanticError)
			if !ok || se.GoType != reflect.TypeFor[complex128]() || out.Len() != 0 {
				t.Fatalf("row %+v: output %q, error %v", row, out.String(), err)
			}
			payload = string(export.Encoder(enc).Buf)
			diagnostic = "type"
		}
		if got := payload + "|" + diagnostic; got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d marshalObjectAny cases passed", len(rows))
}
