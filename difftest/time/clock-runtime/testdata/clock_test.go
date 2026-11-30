package time_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
	"testing/synctest"
	"time"
)

func TestGoLeanClockRuntime(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_CLOCK_RUNTIME"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	synctest.Test(t, func(t *testing.T) {
		for i := 0; ; i++ {
			var c struct {
				Advance, Duration, Delta int64
				Wall, Ext                uint64
				Mode                     int
				Want                     string
			}
			if err := dec.Decode(&c); err != nil {
				if err == io.EOF && i > 0 {
					t.Logf("%d pinned rows", i)
					return
				}
				t.Fatal(err)
			}
			time.Sleep(time.Duration(c.Advance))
			current, since, until, when, sent, ok := time.GoLeanClockRuntime(c.Wall, c.Ext, c.Duration, c.Delta, c.Mode)
			send := "nil"
			if c.Mode == 2 {
				send = "full"
			}
			if ok {
				send = fmt.Sprintf("%d,%d,%d", sent[0], sent[1], sent[2])
			}
			got := fmt.Sprintf("%d,%d,%d|%d|%d|%d|%s", current[0], current[1], current[2], since, until, when, send)
			if got != c.Want {
				t.Fatalf("row %d %+v: Go %q, Lean %q", i, c, got, c.Want)
			}
		}
	})
}
