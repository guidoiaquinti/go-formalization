package json

import (
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"errors"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanMakeSliceArshaler(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MAKE_SLICE_ARSHALER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		State, Mask int
		Input       string
		Expected    string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 84 {
		t.Fatalf("got %d cases, want 84", len(rows))
	}
	typ := reflect.TypeFor[[]int]()
	codec := makeSliceArshaler(typ)
	for _, row := range rows {
		dec := jsontext.NewDecoder(strings.NewReader(row.Input))
		opts := dec.Options().(*jsonopts.Struct)
		for index, flag := range []jsonflags.Bools{jsonflags.MergeWithLegacySemantics,
			jsonflags.ReportErrorsWithLegacySemantics} {
			if row.Mask>>index&1 != 0 {
				opts.Flags.Set(flag | 1)
			}
		}
		var target []int
		if row.State != 0 {
			target = []int{7, 8}[:row.State-1]
		}
		err := codec.unmarshal(dec, addressableValue{reflect.ValueOf(&target).Elem(), false}, opts)
		var status string
		var semantic *SemanticError
		switch {
		case err == nil:
			status = "ok"
		case errors.As(err, &semantic) && semantic.GoType == reflect.TypeFor[int]():
			status = "element"
		case errors.As(err, &semantic) && semantic.GoType == typ:
			status = "type"
		default:
			t.Fatalf("row %+v: unexpected error: %v", row, err)
		}
		payload := "nil"
		if target != nil {
			fields := make([]string, len(target))
			for i, value := range target {
				fields[i] = strconv.Itoa(value)
			}
			payload = "[" + strings.Join(fields, ",") + "]"
		}
		if got := payload + "|" + status; got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d makeSliceArshaler cases passed", len(rows))
}
