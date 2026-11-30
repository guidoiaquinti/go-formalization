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

func zoneOctets(raw string) string {
	cells := make([]string, len(raw))
	for i := range len(raw) {
		cells[i] = strconv.Itoa(int(raw[i]))
	}
	return strings.Join(cells, ",")
}

func TestGoLeanZoneLexical(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_ZONE_LEXICAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Input    []byte
			Min, Max int
			Want     string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per declaration", i)
				return
			}
			t.Fatal(err)
		}
		n, panics, oks, txt := time.GoLeanZoneLexical(string(c.Input), c.Min, c.Max)
		a, b := strconv.Itoa(n[0]), strconv.Itoa(n[1])
		if panics[0] {
			a = "panic"
		}
		if panics[1] {
			b = "panic"
		}
		z, name, num, offset := "bad", "bad", "bad", "bad"
		if oks[0] {
			z = strconv.Itoa(n[2])
		}
		if oks[1] {
			name = zoneOctets(txt[0]) + ":" + zoneOctets(txt[1])
		}
		if oks[2] {
			num = fmt.Sprintf("%d:%s", n[3], zoneOctets(txt[2]))
		}
		if oks[3] {
			offset = fmt.Sprintf("%d:%s", n[4], zoneOctets(txt[3]))
		}
		got := strings.Join([]string{a, b, z, name, num, offset}, "|")
		if got != c.Want {
			t.Fatalf("row %d (%q): Go %q Lean %q", i, c.Input, got, c.Want)
		}
	}
}
