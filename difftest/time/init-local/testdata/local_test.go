package time_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGoLeanInitLocal(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_INIT_LOCAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	t.Setenv("TZ", "")
	dec := gob.NewDecoder(f)
	sources := []string{os.Getenv("GOLEAN_TIME_INIT_LOCAL_SOURCE")}
	for i := 0; ; i++ {
		var c struct {
			Present bool
			TZ      string
			Prior   int
			Want    string
		}
		if err := dec.Decode(&c); err == io.EOF && i > 0 {
			t.Logf("%d directly observed initLocal cases", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		if c.Present {
			err = os.Setenv("TZ", c.TZ)
		} else {
			err = os.Unsetenv("TZ")
		}
		if err != nil {
			t.Fatal(err)
		}
		name, offset := time.GoLeanInitLocal(sources, c.Prior)
		fields := make([]string, len(name))
		for j, octet := range []byte(name) {
			fields[j] = strconv.Itoa(int(octet))
		}
		if got := fmt.Sprintf("%s|%d", strings.Join(fields, ","), offset); got != c.Want {
			t.Fatalf("row %d with present=%t TZ=%q, prior=%d: got %q, want %q", i, c.Present, c.TZ, c.Prior, got, c.Want)
		}
	}
}
