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

func TestGoLeanMarshalArrayAny(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MARSHAL_ARRAY_ANY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Kind, Custom, NilAsNull int
		Expected                string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 16 {
		t.Fatalf("got %d cases, want 16", len(rows))
	}
	inputs := [][]any{nil, {}, {true, nil}, {true, complex(1, 2), 17}}
	for _, row := range rows {
		var out bytes.Buffer
		enc := jsontext.NewEncoder(&out)
		opts := enc.Options().(*jsonopts.Struct)
		if row.NilAsNull == 1 {
			opts.Flags.Set(jsonflags.FormatNilSliceAsNull | 1)
		}
		if row.Custom == 1 {
			opts.Marshalers = MarshalToFunc(func(e *jsontext.Encoder, _ complex128) error {
				return e.WriteToken(jsontext.False)
			})
		}
		err := marshalArrayAny(enc, inputs[row.Kind], opts)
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
	t.Logf("%d marshalArrayAny cases passed", len(rows))
}
