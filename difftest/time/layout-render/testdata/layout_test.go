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

func octets(raw []byte) string {
	a := make([]string, len(raw))
	for i, b := range raw {
		a[i] = strconv.Itoa(int(b))
	}
	return strings.Join(a, ",")
}

func TestGoLeanLayoutRender(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_LAYOUT_RENDER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Wall, Ext            uint64
			Mode, Offset         int
			Prefix, Name, Layout []byte
			Want                 string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows", i)
				return
			}
			t.Fatal(err)
		}
		text, appended, general := time.GoLeanLayoutRender(c.Wall, c.Ext, c.Mode, c.Offset, c.Prefix, c.Name, c.Layout)
		got := octets([]byte(text)) + "|" + octets(appended) + "|" + octets(general)
		if got != c.Want {
			t.Fatalf("row %d %+v, layout %q: Go %q, Lean %q", i, c, c.Layout, got, c.Want)
		}
	}
}
