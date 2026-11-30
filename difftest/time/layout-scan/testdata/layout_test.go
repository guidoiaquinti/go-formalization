package time_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func layoutBytes(raw string) string {
	parts := make([]string, len(raw))
	for i := range len(raw) {
		parts[i] = strconv.Itoa(int(raw[i]))
	}
	return strings.Join(parts, ",")
}

func TestGoLeanLayoutScan(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_LAYOUT_SCAN"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			Layout []byte
			Want   string
		}
		if err := dec.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned layout rows", i)
				return
			}
			t.Fatal(err)
		}
		before, code, after := time.GoLeanLayoutChunk(string(row.Layout))
		got := fmt.Sprintf("%s|%d|%s", layoutBytes(before), code, layoutBytes(after))
		if got != row.Want {
			t.Fatalf("row %d layout %q: Go %q, Lean %q", i, row.Layout, got, row.Want)
		}
	}
}
