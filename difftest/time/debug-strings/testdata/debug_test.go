package time_test

import (
	"encoding/gob"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func debugOctets(s string) string {
	out := make([]string, len(s))
	for i := range out {
		out[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(out, ",")
}

func TestGoLeanDebugStrings(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_DEBUG_STRINGS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Wall, Ext    uint64
			Mode, Offset int
			Name         []byte
			Want         string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows", i)
				return
			}
			t.Fatal(err)
		}
		a, b := time.GoLeanDebugStrings(c.Wall, c.Ext, c.Mode, c.Offset, string(c.Name))
		got := debugOctets(a) + "|" + debugOctets(b)
		if got != c.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, c, got, c.Want)
		}
	}
}
