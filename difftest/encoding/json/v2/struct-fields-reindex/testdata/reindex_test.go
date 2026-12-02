package json

import (
	"encoding/gob"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanStructFieldsReindex(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_STRUCT_FIELDS_REINDEX"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Paths    [][]int
		Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 150 {
		t.Fatalf("got %d cases, want 150", len(rows))
	}
	for _, row := range rows {
		sf := structFields{flattened: make([]structField, 2)}
		for i := range sf.flattened {
			sf.flattened[i] = structField{id: i + 10, index0: -1, index: slices.Clone(row.Paths[i])}
		}
		if len(row.Paths) == 3 {
			sf.embeddedFallback = &structField{id: 12, index0: -1, index: slices.Clone(row.Paths[2])}
		}
		sf.byActualName = map[string]*structField{"a": &sf.flattened[0]}
		sf.byFoldedName = map[string][]*structField{"a": {&sf.flattened[0], &sf.flattened[1]}}
		fields := []*structField{&sf.flattened[0], &sf.flattened[1], sf.embeddedFallback}
		original := [][]int{fields[0].index, fields[1].index}
		if fields[2] != nil {
			original = append(original, fields[2].index)
		}

		sf.reindex()

		if sf.byActualName["a"] != fields[0] || sf.byFoldedName["a"][0] != fields[0] ||
			sf.byFoldedName["a"][1] != fields[1] || sf.embeddedFallback != fields[2] {
			t.Fatalf("row %+v: changed field references", row)
		}
		var result []string
		for i, field := range fields {
			if field == nil {
				result = append(result, "absent")
				continue
			}
			if field.id != i+10 || (len(field.index) > 0 && &field.index[0] != &original[i][1]) {
				t.Fatalf("row %+v: changed field metadata or tail storage", row)
			}
			tail := "nil"
			if field.index != nil {
				var parts []string
				for _, n := range field.index {
					parts = append(parts, strconv.Itoa(n))
				}
				tail = strings.Join(parts, ",")
			}
			result = append(result, fmt.Sprintf("%d:%s", field.index0, tail))
		}
		if got := strings.Join(result, "|"); got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d structFields.reindex cases passed", len(rows))
}
