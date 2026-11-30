package jsontext

import (
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanCompareObjectMember(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPARE_OBJECT_MEMBER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		XName, XBuffer, YName, YBuffer string
		Want                           int
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60294 {
		t.Fatalf("got %d rows", len(rows))
	}
	for i, r := range rows {
		x := objectMember{name: []byte(r.XName), buffer: []byte(r.XBuffer)}
		y := objectMember{name: []byte(r.YName), buffer: []byte(r.YBuffer)}
		if got := x.Compare(y); got != r.Want {
			t.Fatalf("row %d %+v: Compare = %d", i, r, got)
		}
	}
	t.Logf("%d cases passed", len(rows))
}
