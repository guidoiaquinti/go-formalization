package json

import (
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"maps"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanMakeMapArshaler(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MAKE_MAP_ARSHALER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Existing        bool
		Mask            int
		Input, Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 128 {
		t.Fatalf("got %d cases, want 128", len(rows))
	}
	codec := makeMapArshaler(reflect.TypeFor[map[int]int]())
	for _, row := range rows {
		var target map[int]int
		if row.Existing {
			target = map[int]int{0: 7, 9: 8}
		}
		dec := jsontext.NewDecoder(strings.NewReader(row.Input))
		opts := dec.Options().(*jsonopts.Struct)
		for index, flag := range []jsonflags.Bools{jsonflags.MergeWithLegacySemantics,
			jsonflags.ReportErrorsWithLegacySemantics, jsonflags.AllowDuplicateNames} {
			if row.Mask>>index&1 != 0 {
				opts.Flags.Set(flag | 1)
			}
		}
		err := codec.unmarshal(dec, addressableValue{reflect.ValueOf(&target).Elem(), false}, opts)
		status := "ok"
		if err != nil {
			var semantic *SemanticError
			switch {
			case errors.Is(err, jsontext.ErrDuplicateName):
				status = "duplicate"
			case errors.As(err, &semantic) && semantic.GoType == reflect.TypeFor[int]():
				status = "value"
				if errors.Is(err, strconv.ErrSyntax) {
					status = "key"
				}
			default:
				t.Fatalf("row %+v: unexpected error: %v", row, err)
			}
		}
		payload := "nil"
		if target != nil {
			var fields []string
			for _, key := range slices.Sorted(maps.Keys(target)) {
				fields = append(fields, fmt.Sprintf("%d:%d", key, target[key]))
			}
			payload = "{" + strings.Join(fields, ",") + "}"
		}
		if got := payload + "|" + status; got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d makeMapArshaler cases passed", len(rows))
}
