package json

import (
	"encoding/gob"
	"os"
	"testing"
	"time"
)

func TestGoLeanDurationUnmarshal(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DURATION_UNMARSHAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Initial, Want int64
		Base          uint64
		Input         string
		Failed        bool
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60066 {
		t.Fatalf("got %d cases, want 60066", len(rows))
	}
	for i, r := range rows {
		a := durationArshaler{td: time.Duration(r.Initial), base: r.Base}
		err := a.unmarshal([]byte(r.Input))
		if (err != nil) != r.Failed || int64(a.td) != r.Want || a.base != r.Base {
			t.Fatalf("row %d %+v: got duration %d, base %d, error %v", i, r, a.td, a.base, err)
		}
	}
	t.Logf("%d durationArshaler.unmarshal cases passed", len(rows))
}
