package time_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"
	"time"
)

func TestGoLeanRFC3339Decode(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_RFC3339_DECODE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			Raw              []byte
			Mode, West, East int
			Want             string
		}
		if err := dec.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per instantiation", i)
				return
			}
			t.Fatal(err)
		}
		words, offset, ok := time.GoLeanDecodeRFC3339(row.Raw, row.Mode, row.West, row.East)
		got := fmt.Sprintf("%t:%d,%d,%d,%d", ok, words[0], words[1], words[2], offset)
		if got != row.Want {
			t.Fatalf("row %d (%q): Go %q, Lean %q", i, row.Raw, got, row.Want)
		}
	}
}
