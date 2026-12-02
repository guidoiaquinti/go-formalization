package json

import (
	"encoding/gob"
	"os"
	"testing"
	"time"
)

func TestGoLeanAppendTimeUnix(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_APPEND_TIME_UNIX"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Sec, Nsec    int64
		Scale        uint64
		Prefix, Want string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60220 {
		t.Fatalf("got %d cases, want 60220", len(rows))
	}
	for i, r := range rows {
		got := appendTimeUnix([]byte(r.Prefix), time.Unix(r.Sec, r.Nsec), r.Scale)
		if string(got) != r.Want {
			t.Fatalf("row %d sec %d nsec %d scale %d prefix %q: got %q, want %q",
				i, r.Sec, r.Nsec, r.Scale, r.Prefix, got, r.Want)
		}
	}
	t.Logf("%d appendTimeUnix cases passed", len(rows))
}
