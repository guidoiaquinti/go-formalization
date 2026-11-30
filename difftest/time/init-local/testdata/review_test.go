package time_test

import (
	"encoding/gob"
	"errors"
	"io"
	"os"
	"testing"
	"time"
)

func TestGoLeanInitLocalReview(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_INIT_LOCAL_REVIEW_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	sources := []string{os.Getenv("GOLEAN_INIT_LOCAL_REVIEW_FIRST"), os.Getenv("GOLEAN_INIT_LOCAL_REVIEW_SECOND")}
	t.Setenv("TZ", "")
	for i := 0; ; i++ {
		var row struct {
			Present           bool
			TZ, WantName      string
			Prior, WantOffset int
		}
		if err := dec.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no review fixtures")
			}
			t.Logf("%d native initLocal review fixtures", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		if row.Present {
			err = os.Setenv("TZ", row.TZ)
		} else {
			err = os.Unsetenv("TZ")
		}
		if err != nil {
			t.Fatal(err)
		}
		name, offset := time.GoLeanInitLocal(sources, row.Prior)
		if name != row.WantName || offset != row.WantOffset {
			t.Fatalf("row %d TZ %q, present %t: got %q/%d, want %q/%d",
				i, row.TZ, row.Present, name, offset, row.WantName, row.WantOffset)
		}
	}
}
