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

func tzBytes(raw string) string {
	c := make([]string, len(raw))
	for i := range len(raw) {
		c[i] = strconv.Itoa(int(raw[i]))
	}
	return strings.Join(c, ",")
}

func TestGoLeanTZRules(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_TZ_RULES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Rule, Spec   []byte
			Year, Offset int
			Fields       [5]int
			Last, Sec    int64
			Want         string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per declaration", i)
				return
			}
			t.Fatal(err)
		}
		r, s, ok, sec := time.GoLeanTransitionRule(string(c.Rule), c.Year, c.Fields, c.Offset)
		name, off, start, stop, dst, valid := time.GoLeanTZSelection(string(c.Spec), c.Last, c.Sec)
		rule, selection := "bad", "bad"
		if ok {
			rule = fmt.Sprintf("%d,%d,%d,%d,%d:%s", r[0], r[1], r[2], r[3], r[4], tzBytes(s))
		}
		if valid {
			selection = fmt.Sprintf("%s:%d,%d,%d,%t", tzBytes(name), off, start, stop, dst)
		}
		if got := fmt.Sprintf("%s|%d|%s", rule, sec, selection); got != c.Want {
			t.Fatalf("row %d rule %q spec %q: Go %q, Lean %q", i, c.Rule, c.Spec, got, c.Want)
		}
	}
}
