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
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanUnmarshalValueAny(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_UNMARSHAL_VALUE_ANY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input    string
		Raw      bool
		Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 24 {
		t.Fatalf("got %d cases, want 24", len(rows))
	}
	for _, row := range rows {
		dec := jsontext.NewDecoder(strings.NewReader(row.Input))
		opts := dec.Options().(*jsonopts.Struct)
		if row.Raw {
			opts.Flags.Set(jsonflags.UnmarshalAnyWithRawNumber | 1)
		}
		value, err := unmarshalValueAny(dec, opts)
		var result string
		switch v := value.(type) {
		case nil:
			result = "nil"
		case bool:
			result = fmt.Sprintf("bool:%t", v)
		case string:
			result = "string:" + v
		case float64:
			result = fmt.Sprintf("float:%g", v)
		case map[string]any:
			result = fmt.Sprintf("object:%d", len(v))
		case []any:
			result = fmt.Sprintf("array:%d", len(v))
		default:
			if number, ok := v.(interface{ String() string }); ok && fmt.Sprintf("%T", v) == "json.Number" {
				result = "raw:" + number.String()
			} else {
				t.Fatalf("input %q: unexpected type %T", row.Input, v)
			}
		}
		var diagnostic string
		var semantic *SemanticError
		var syntax *jsontext.SyntacticError
		switch {
		case err == nil:
			diagnostic = "ok"
		case errors.Is(err, io.EOF):
			diagnostic = "eof"
		case errors.As(err, &semantic) && errors.Is(err, strconv.ErrRange):
			diagnostic = "range"
		case errors.As(err, &syntax):
			diagnostic = "syntax"
		default:
			t.Fatalf("input %q: unexpected error %v", row.Input, err)
		}
		if got := result + "|" + diagnostic; got != row.Expected {
			t.Fatalf("input %q (raw %t): got %q, want %q", row.Input, row.Raw, got, row.Expected)
		}
	}
	t.Logf("%d unmarshalValueAny cases passed", len(rows))
}
