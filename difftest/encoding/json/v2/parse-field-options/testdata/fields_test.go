package json

import (
	"encoding/gob"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"
)

func TestGoLeanParseFieldOptions(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_PARSE_FIELD_OPTIONS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Tag, Expected               string
		Exported, Anonymous, Tagged bool
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 80 {
		t.Fatalf("got %d cases, want 80", len(rows))
	}
	for _, row := range rows {
		sf := reflect.StructField{Name: "Field", Anonymous: row.Anonymous}
		if !row.Exported {
			sf.PkgPath = "example"
		}
		if row.Tagged {
			sf.Tag = reflect.StructTag("json:" + strconv.Quote(row.Tag))
		}
		options, ignored, err := parseFieldOptions(sf)
		var flags int
		for i, set := range []bool{options.embed, options.omitzero, options.omitempty, options.string} {
			if set {
				flags |= 1 << i
			}
		}
		got := fmt.Sprintf("%s|%s|%t|%t|%d|%d|%s|%t|%t", options.name, options.quotedName,
			options.hasName, options.nameNeedEscape, options.casing, flags, options.format, ignored, err != nil)
		if got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d parseFieldOptions cases passed", len(rows))
}
