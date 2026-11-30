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

func lookupBytes(s string) string {
	out := make([]string, len(s))
	for i := range len(s) {
		out[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(out, ",")
}
func TestGoLeanLocationLookup(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_LOCATION_LOOKUP"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := json.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Fields [15]int
			Sec    int64
			Want   string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per declaration", i)
				return
			}
			t.Fatal(err)
		}
		tag, name, used, first, zn, off, start, stop, dst, named, ok := time.GoLeanLocationLookup(c.Fields, c.Sec)
		match := "none"
		if ok {
			match = strconv.Itoa(named)
		}
		got := fmt.Sprintf("%d|%s|%t|%d|%s:%d,%d,%d,%t|%s", tag, lookupBytes(name), used, first, lookupBytes(zn), off, start, stop, dst, match)
		if got != c.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, c, got, c.Want)
		}
	}
}
