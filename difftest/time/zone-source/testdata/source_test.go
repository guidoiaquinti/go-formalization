package time_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGoLeanZoneSource(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_ZONE_SOURCE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	checkRoot := runtime.GOOS != "android" && runtime.GOOS != "ios"
	for i := 0; ; i++ {
		var c struct {
			Raw  []byte
			Want string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows", i)
				return
			}
			t.Fatal(err)
		}
		dots, root, ok := time.GoLeanZoneSource(string(c.Raw), checkRoot)
		path := "-"
		if checkRoot {
			path = "none"
			if ok {
				octets := make([]string, len(root))
				for i := range octets {
					octets[i] = strconv.Itoa(int(root[i]))
				}
				path = "some:" + strings.Join(octets, ",")
			} else if root != "" {
				t.Fatalf("failed path returned %q", root)
			}
		}
		if got := fmt.Sprintf("%t|%s", dots, path); got != c.Want {
			t.Fatalf("row %d raw %q: Go %q, Lean %q", i, c.Raw, got, c.Want)
		}
	}
}
