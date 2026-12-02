package json

import (
	"bytes"
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"errors"
	"os"
	"reflect"
	"testing"
)

func TestGoLeanMarshalEmbeddedFallbackAll(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MARSHAL_EMBEDDED_FALLBACK_ALL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Index    int
		Check    bool
		Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 20 {
		t.Fatalf("got %d cases, want 20", len(rows))
	}
	rawInputs := []string{"", "", `{"z":1,"b":2}`, `{"a":2}`, "[]", `{"z":1} []`, `{"z":!}`}
	maps := []map[string]int{nil, {"z": 1, "b": 2}, {"z": 1, "a": 2}}
	for _, row := range rows {
		var target struct {
			Raw *jsontext.Value
			Map map[string]int
		}
		field := structField{}
		if row.Index >= 7 {
			field.index0 = 1
			field.fncs = makeIntArshaler(reflect.TypeFor[int]())
			target.Map = maps[row.Index-7]
		} else if row.Index != 0 {
			raw := jsontext.Value(rawInputs[row.Index])
			target.Raw = &raw
		}
		var out bytes.Buffer
		enc := jsontext.NewEncoder(&out, jsontext.AllowDuplicateNames(true))
		opts := enc.Options().(*jsonopts.Struct)
		opts.Flags.Set(jsonflags.Deterministic | 1)
		for _, tok := range []jsontext.Token{jsontext.BeginObject, jsontext.String("a"), jsontext.Int(0)} {
			if err := enc.WriteToken(tok); err != nil {
				t.Fatal(err)
			}
		}
		var insert func([]byte) bool
		if row.Check {
			seen := map[string]bool{"a": true}
			insert = func(name []byte) bool {
				key := string(name)
				if seen[key] {
					return false
				}
				seen[key] = true
				return true
			}
		}
		err := marshalEmbeddedFallbackAll(enc, addressableValue{reflect.ValueOf(&target).Elem(), false},
			opts, &field, insert)
		status := "ok"
		if err != nil {
			var syntax *jsontext.SyntacticError
			switch {
			case errors.Is(err, errRawEmbedNotObject):
				status = "object"
			case errors.Is(err, jsontext.ErrDuplicateName):
				status = "duplicate"
			case errors.As(err, &syntax):
				status = "raw"
			default:
				t.Fatalf("row %+v: unexpected error: %v", row, err)
			}
		}
		got := out.String() + string(export.Encoder(enc).Buf) + "|" + status
		if got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d marshalEmbeddedFallbackAll cases passed", len(rows))
}
