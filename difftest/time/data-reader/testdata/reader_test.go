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

func readOctets(b []byte) string {
	r := make([]string, len(b))
	for i, v := range b {
		r[i] = strconv.Itoa(int(v))
	}
	return strings.Join(r, ",")
}
func readSlice(b []byte) string {
	if b == nil {
		return "nil"
	}
	return "data:" + readOctets(b)
}
func readState(o time.GoLeanReaderObs) string {
	return fmt.Sprintf("%s:%t", readSlice(o.Remaining), o.Failed)
}
func readNumber(o time.GoLeanReaderObs) string {
	value := "bad"
	if o.OK {
		value = strconv.FormatUint(o.Number, 10)
	}
	return value + ":" + readState(o)
}

func TestGoLeanDataReader(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_DATA_READER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := json.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Raw         []byte
			Count       int
			Nil, Sticky bool
			Want        string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per declaration", i)
				return
			}
			t.Fatal(err)
		}
		raw := c.Raw
		if c.Nil {
			raw = nil
		} else if raw == nil {
			raw = make([]byte, 0)
		}
		obs, a, b, str, failure := time.GoLeanDataReader(raw, c.Count, c.Sticky)
		read := readSlice(obs[0].Return)
		if obs[0].Panic {
			read = "panic"
		}
		got := strings.Join([]string{read + ":" + readState(obs[0]), readSlice(obs[1].Return) + ":" + readState(obs[1]),
			readNumber(obs[2]), readNumber(obs[3]), readNumber(obs[4]), strconv.Itoa(a), strconv.Itoa(b),
			readOctets([]byte(str)), readOctets([]byte(failure))}, "|")
		if got != c.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, c, got, c.Want)
		}
	}
}
