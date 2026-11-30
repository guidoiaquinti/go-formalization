package time_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestGoLeanCivilParse(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_CIVIL_PARSE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			Kind, Offset int
			Value, Want  string
		}
		if err := dec.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows", i)
				return
			}
			t.Fatal(err)
		}
		var cells [3]string
		for j, o := range time.GoLeanCivilParse(row.Kind, row.Offset, row.Value) {
			if o.Err != nil {
				if _, ok := o.Err.(*time.ParseError); !ok || o.Wall != 0 || o.Ext != 0 || o.Tag != 0 {
					t.Fatal(o)
				}
				cells[j] = "bad"
			} else {
				cells[j] = fmt.Sprintf("%d,%d,%d,%d", o.Wall, o.Ext, o.Tag, o.Offset)
			}
		}
		got := strings.Join(cells[:], "|")
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
}
