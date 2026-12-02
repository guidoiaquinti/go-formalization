package json

import (
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanTimeInitFormat(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_INIT_FORMAT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Format, Layout string
		Prior, Base    uint64
		OK             bool
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60066 {
		t.Fatalf("got %d cases, want 60066", len(rows))
	}
	for i, r := range rows {
		a := timeArshaler{base: r.Prior, format: "prior", looseRFC3339: true}
		ok := a.initFormat(r.Format)
		if ok != r.OK || a.base != r.Base || a.format != r.Layout || !a.looseRFC3339 {
			t.Fatalf("row %d %+v: got %t, base %d, layout %q", i, r, ok, a.base, a.format)
		}
	}
	t.Logf("%d timeArshaler.initFormat cases passed", len(rows))
}
