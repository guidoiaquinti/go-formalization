package runtime_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanRuntimeRunes(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_RUNES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Mode, Capacity int
			Offset         uint
			Value          int64
			Scratch        bool
			Data           string
			Runes          []rune
			Want           string
		}
		if err := dec.Decode(&c); err == io.EOF && i > 0 {
			t.Logf("%d pinned Go runtime rune cases", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		r := runtime.GoLeanRuntimeRunes(c.Mode, c.Capacity, c.Offset, c.Value, c.Scratch, c.Data, c.Runes)
		var got string
		switch c.Mode {
		case 0:
			values := make([]string, len(r.Runes))
			for i, v := range r.Runes {
				values[i] = strconv.Itoa(int(v))
			}
			got = fmt.Sprintf("%d|%d:%d|%t:%s", r.Count, r.Rune, r.Next, r.Scratch, strings.Join(values, ","))
		case 1:
			got = octets(r.Packet) + "|" + octets(r.Converted)
		case 2:
			got = fmt.Sprintf("%t:%s", r.Scratch, octets(r.Converted))
		}
		if got != c.Want {
			t.Fatalf("row %d %+v: Go %q, want %q", i, c, got, c.Want)
		}
	}
}

func octets(s string) string {
	out := make([]string, len(s))
	for i, b := range []byte(s) {
		out[i] = strconv.Itoa(int(b))
	}
	return strings.Join(out, ",")
}
