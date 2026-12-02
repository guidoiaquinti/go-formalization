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
	"sort"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanUnmarshalObjectAny(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_UNMARSHAL_OBJECT_ANY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input    string
		Legacy   bool
		Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 16 {
		t.Fatalf("got %d cases, want 16", len(rows))
	}
	for _, row := range rows {
		dec := jsontext.NewDecoder(strings.NewReader(row.Input), jsontext.AllowDuplicateNames(true))
		opts := dec.Options().(*jsonopts.Struct)
		if row.Legacy {
			opts.Flags.Set(jsonflags.ReportErrorsWithLegacySemantics | 1)
		}
		values, err := unmarshalObjectAny(dec, opts)
		payload := "nil-map"
		if values != nil {
			fields := make([]string, 0, len(values))
			for name, value := range values {
				var field string
				switch v := value.(type) {
				case nil:
					field = "nil"
				case bool:
					field = strconv.FormatBool(v)
				case float64:
					field = fmt.Sprintf("%g", v)
				default:
					t.Fatalf("input %q: unexpected value type %T", row.Input, v)
				}
				fields = append(fields, name+"="+field)
			}
			sort.Strings(fields)
			payload = "{" + strings.Join(fields, ",") + "}"
		}
		var diagnostic string
		var semantic *SemanticError
		var syntax *jsontext.SyntacticError
		switch {
		case err == nil:
			diagnostic = "ok"
		case errors.Is(err, io.EOF):
			diagnostic = "eof"
		case errors.Is(err, io.ErrUnexpectedEOF):
			diagnostic = "unexpected-eof"
		case errors.As(err, &semantic) && errors.Is(err, strconv.ErrRange):
			diagnostic = "range:" + string(semantic.JSONPointer)
		case errors.Is(err, jsontext.ErrDuplicateName):
			diagnostic = "duplicate"
		case errors.As(err, &syntax):
			diagnostic = "syntax"
		default:
			t.Fatalf("input %q: unexpected error %v", row.Input, err)
		}
		if got := payload + "|" + diagnostic; got != row.Expected {
			t.Fatalf("input %q (legacy %t): got %q, want %q", row.Input, row.Legacy, got, row.Expected)
		}
	}
	t.Logf("%d unmarshalObjectAny cases passed", len(rows))
}
