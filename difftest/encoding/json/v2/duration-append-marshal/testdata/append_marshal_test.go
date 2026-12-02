package json

import (
	"encoding/gob"
	"os"
	"testing"
	"time"
)

func TestGoLeanDurationAppendMarshal(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DURATION_APPEND_MARSHAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var fixtures []struct {
		Duration int64
		Base     uint64
		Prefix   string
		Want     string
	}
	if err := gob.NewDecoder(f).Decode(&fixtures); err != nil {
		t.Fatal(err)
	}
	if len(fixtures) != 60270 {
		t.Fatalf("got %d cases, want 60270", len(fixtures))
	}
	for i, r := range fixtures {
		a := durationArshaler{td: time.Duration(r.Duration), base: r.Base}
		got, err := a.appendMarshal([]byte(r.Prefix))
		if err != nil || string(got) != r.Want {
			t.Fatalf("row %d duration %d base %d prefix %q: got %q, %v; want %q",
				i, r.Duration, r.Base, r.Prefix, got, err, r.Want)
		}
	}
	t.Logf("%d durationArshaler.appendMarshal cases passed", len(fixtures))
}
