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

func TestGoLeanZoneUtilities(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_ZONE_UTILITIES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var r struct {
			Query  [3]int
			Fields [5]int
			Zones  [][3]int
			Want   string
		}
		if err := dec.Decode(&r); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows", i)
				return
			}
			t.Fatal(err)
		}
		index, result, copied := time.GoLeanZoneUtilities(r.Query, r.Fields, r.Zones)
		observation := []string{strconv.Itoa(index)}
		for j, s := range result {
			bytes := make([]string, len(s))
			for k := range bytes {
				bytes[k] = strconv.Itoa(int(s[k]))
			}
			observation = append(observation, fmt.Sprintf("%s:%t", strings.Join(bytes, ","), copied[j]))
		}
		if got := strings.Join(observation, "|"); got != r.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, r, got, r.Want)
		}
	}
}
