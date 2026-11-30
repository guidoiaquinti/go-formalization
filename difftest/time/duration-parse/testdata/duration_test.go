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

func durationBytes(s string) string {
	parts := make([]string, len(s))
	for i := range len(s) {
		parts[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(parts, ",")
}

func TestGoLeanDurationParse(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_DURATION_PARSE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Input, Msg, Layout, LayoutElem, ValueElem []byte
			Want                                      string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per declaration", i)
				return
			}
			t.Fatal(err)
		}
		input, msg := string(c.Input), string(c.Msg)
		d, err := time.ParseDuration(input)
		out := fmt.Sprintf("ok:%d", d)
		if err != nil {
			if d != 0 {
				t.Fatal("duration failure returned nonzero result")
			}
			out = "error:" + durationBytes(err.Error())
		}
		quoted, durationErr := time.GoLeanDurationDiagnostic(input, msg)
		parseErr := (&time.ParseError{Layout: string(c.Layout), Value: input, LayoutElem: string(c.LayoutElem), ValueElem: string(c.ValueElem), Message: msg}).Error()
		got := strings.Join([]string{out, durationBytes(quoted), durationBytes(durationErr), durationBytes(parseErr)}, "|")
		if got != c.Want {
			t.Fatalf("row %d input %q: Go %q, Lean %q", i, c.Input, got, c.Want)
		}
	}
}
