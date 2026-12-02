package json

import (
	"encoding/gob"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type leanFieldsA struct{ X, A int }
type leanFieldsB struct {
	X int `json:"X"`
	B int
}
type leanFieldsC struct{ X, C int }
type leanFieldsFallback struct {
	F map[string]int `json:",embed"`
}

func TestGoLeanMakeStructFields(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MAKE_STRUCT_FIELDS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Index    int
		Expected string
		Conflict bool
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	inputs := []any{
		struct {
			leanFieldsA
			leanFieldsB
			Z int
		}{},
		struct {
			leanFieldsA
			leanFieldsC
			Z int
		}{},
		struct {
			leanFieldsA
			leanFieldsB
			X int
		}{},
		reflect.Zero(reflect.StructOf([]reflect.StructField{
			{Name: "A", Type: reflect.TypeFor[int](), Tag: `json:"x"`},
			{Name: "B", Type: reflect.TypeFor[int](), Tag: `json:"x"`},
		})).Interface(),
		struct {
			leanFieldsFallback
			F map[string]int `json:",embed"`
		}{},
		struct {
			F map[string]int `json:",embed"`
			G map[string]int `json:",embed"`
		}{},
		struct {
			leanFieldsFallback
			Z int
		}{},
	}
	if len(rows) != len(inputs) {
		t.Fatalf("got %d cases, want %d", len(rows), len(inputs))
	}
	pathText := func(field *structField) string {
		path := []string{strconv.Itoa(field.index0)}
		for _, index := range field.index {
			path = append(path, strconv.Itoa(index))
		}
		return strings.Join(path, ".")
	}
	for _, row := range rows {
		typ := reflect.TypeOf(inputs[row.Index])
		fields, err := makeStructFields(typ)
		if (err != nil) != row.Conflict {
			t.Fatalf("row %+v: unexpected conflict response: %v", row, err)
		}
		if err != nil && err.GoType != typ {
			t.Fatalf("row %+v: unexpected error type: %v", row, err)
		}
		if len(fields.byActualName) != len(fields.flattened) {
			t.Fatalf("row %+v: wrong number of indexed names", row)
		}
		var parts []string
		for i := range fields.flattened {
			field := &fields.flattened[i]
			if fields.byActualName[field.name] != field {
				t.Fatalf("row %+v: exact-name index does not point to %s", row, field.name)
			}
			parts = append(parts, fmt.Sprintf("%s:%d:%s", field.name, field.id, pathText(field)))
		}
		fallback := "-"
		if fields.embeddedFallback != nil {
			fallback = pathText(fields.embeddedFallback)
		}
		if got := strings.Join(parts, ",") + "|" + fallback; got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d makeStructFields cases passed", len(rows))
}
