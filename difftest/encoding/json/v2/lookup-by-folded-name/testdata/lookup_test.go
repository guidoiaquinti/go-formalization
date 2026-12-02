package json

import (
	"encoding/gob"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanLookupByFoldedName(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_LOOKUP_BY_FOLDED_NAME"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input, Expected string
		Enabled         bool
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60024 {
		t.Fatalf("got %d cases, want 60024", len(rows))
	}
	fields := []*structField{{id: 4}, {id: 1}, {id: 7}, {id: 8}, {id: 9}, {id: 3}}
	full := structFields{byFoldedName: map[string][]*structField{
		"AB": fields[:2], "KΣ": fields[2:3], "�": fields[3:4], "": fields[4:5],
		"EMPTY": {}, "NIL": nil, strings.Repeat("A", 40): fields[5:],
	}}
	for i, row := range rows {
		var index *structFields
		if row.Enabled {
			index = &full
		} else {
			index = &structFields{}
		}
		got := index.lookupByFoldedName([]byte(row.Input))
		result := "nil"
		if got != nil {
			var ids []string
			for _, field := range got {
				ids = append(ids, strconv.Itoa(field.id))
			}
			result = "set:" + strings.Join(ids, ",")
			if len(got) > 0 {
				for _, field := range fields {
					if got[0].id == field.id && got[0] != field {
						t.Fatalf("row %d: changed field identity", i)
					}
				}
			}
		}
		if result != row.Expected {
			t.Fatalf("row %d %+v: got %q", i, row, result)
		}
	}
	t.Logf("%d structFields.lookupByFoldedName cases passed", len(rows))
}
