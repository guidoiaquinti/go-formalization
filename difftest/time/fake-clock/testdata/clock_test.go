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

func TestGoLeanFakeClock(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_FAKE_CLOCK"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	outside := time.GoLeanFakeClockIsBubbled()
	observe := func() string {
		nano, sec, nsec, mono, bubble := time.GoLeanFakeClockObserve()
		return fmt.Sprintf("%d,%d,%d,%d,%t", nano, sec, nsec, mono, bubble)
	}
	synctest.Test(t, func(t *testing.T) {
		for i := 0; ; i++ {
			var row struct {
				Duration int64
				Want     string
			}
			if err := dec.Decode(&row); err != nil {
				if err == io.EOF && i > 0 {
					t.Logf("%d pinned rows", i)
					return
				}
				t.Fatal(err)
			}
			before := observe()
			time.Sleep(time.Duration(row.Duration))
			got := fmt.Sprintf("%t|%s|%s", outside, before, observe())
			if got != row.Want {
				t.Fatalf("row %d, duration %d: Go %q, Lean %q", i, row.Duration, got, row.Want)
			}
		}
	})
	if time.GoLeanFakeClockIsBubbled() {
		t.Fatal("bubble survived returning to the caller")
	}
}
