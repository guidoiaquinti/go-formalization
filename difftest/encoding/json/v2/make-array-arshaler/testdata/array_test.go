package json

import (
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestGoLeanMakeArrayArshaler(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MAKE_ARRAY_ARSHALER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Mask     int
		Input    string
		Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 72 {
		t.Fatalf("got %d cases, want 72", len(rows))
	}
	typ := reflect.TypeFor[[2]int]()
	codec := makeArrayArshaler(typ)
	for _, row := range rows {
		dec := jsontext.NewDecoder(strings.NewReader(row.Input))
		opts := dec.Options().(*jsonopts.Struct)
		for index, flag := range []jsonflags.Bools{jsonflags.MergeWithLegacySemantics,
			jsonflags.UnmarshalArrayFromAnyLength, jsonflags.ReportErrorsWithLegacySemantics} {
			if row.Mask>>index&1 != 0 {
				opts.Flags.Set(flag | 1)
			}
		}
		target := [2]int{7, 8}
		err := codec.unmarshal(dec, addressableValue{reflect.ValueOf(&target).Elem(), false}, opts)
		var status string
		var semantic *SemanticError
		switch {
		case err == nil:
			status = "ok"
		case errors.Is(err, errArrayOverflow):
			status = "overflow"
		case errors.Is(err, errArrayUnderflow):
			status = "underflow"
		case errors.As(err, &semantic) && semantic.GoType == reflect.TypeFor[int]():
			status = "element"
		case errors.As(err, &semantic) && semantic.GoType == typ:
			status = "type"
		default:
			t.Fatalf("row %+v: unexpected error: %v", row, err)
		}
		if got := fmt.Sprintf("%d,%d|%s", target[0], target[1], status); got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d makeArrayArshaler cases passed", len(rows))
}
