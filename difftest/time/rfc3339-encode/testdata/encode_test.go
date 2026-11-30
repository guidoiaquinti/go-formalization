package time_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func rfcBytes(raw []byte) string {
	cells := make([]string, len(raw))
	for i, b := range raw {
		cells[i] = strconv.Itoa(int(b))
	}
	return strings.Join(cells, ",")
}

func rfcResult(b []byte, err error) string {
	if err != nil {
		if b != nil {
			panic("wrapper returned bytes on failure")
		}
		return "error:" + err.Error()
	}
	return rfcBytes(b)
}

func TestGoLeanRFC3339Encode(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_RFC3339_ENCODE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := json.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Wall, Ext      uint64
			Offset, Length int
			UTC, Nano      bool
			Back           []byte
			Want           string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per declaration", i)
				return
			}
			t.Fatal(err)
		}
		tm := time.GoLeanRFC3339Time(c.Wall, c.Ext, c.UTC, c.Offset)
		raw := func(operation func([]byte) ([]byte, error)) (b, old []byte, shared bool, err error) {
			old = slices.Clone(c.Back)
			b, err = operation(old[:c.Length:len(old)])
			shared = len(old) == 0 && cap(b) == 0 || len(old) > 0 && cap(b) > 0 && &old[0] == &b[:1][0]
			return
		}
		b, old, shared, _ := raw(func(b []byte) ([]byte, error) { return tm.GoLeanAppendRFC3339(b, c.Nano), nil })
		reg := fmt.Sprintf("%s:%s:%t", rfcBytes(b), rfcBytes(old), shared)
		b, old, shared, err = raw(tm.GoLeanStrictRFC3339)
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		strict := fmt.Sprintf("%s:%s:%t:%s", rfcBytes(b), rfcBytes(old), shared, msg)
		wrapper := func(operation func([]byte) ([]byte, error)) string {
			b, old, shared, err := raw(operation)
			if err != nil {
				shared = false
			}
			return fmt.Sprintf("%s:%s:%t", rfcResult(b, err), rfcBytes(old), shared)
		}
		got := strings.Join([]string{reg, strict, wrapper(tm.GoLeanAppendTo), wrapper(tm.AppendText),
			rfcResult(tm.MarshalText()), rfcResult(tm.MarshalJSON())}, "|")
		if got != c.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, c, got, c.Want)
		}
	}
}
