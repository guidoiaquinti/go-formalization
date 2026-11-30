package json

import (
	"encoding/gob"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestGoLeanDurationInit(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DURATION_INIT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Base     uint64
		Duration int64
		Format   string
		Want     string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60_036 {
		t.Fatalf("got %d cases, expected 60036", len(rows))
	}
	for i, r := range rows {
		d := durationArshaler{base: r.Base, td: time.Duration(r.Duration)}
		ok := d.initFormat(r.Format)
		if got := fmt.Sprintf("%t %d", ok, d.base); got != r.Want || d.td != time.Duration(r.Duration) {
			t.Fatalf("row %d format %q base %d duration %d: Go %q duration %d, expected %q and unchanged duration", i, r.Format, r.Base, r.Duration, got, d.td, r.Want)
		}
	}
	t.Logf("all %d cases passed", len(rows))
}
