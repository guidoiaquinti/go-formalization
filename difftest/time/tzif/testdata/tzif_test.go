package time_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestGoLeanTZif(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_TZIF"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	synctest.Test(t, func(t *testing.T) {
		if now := time.Now().Unix(); now != 946684800 {
			t.Fatalf("unexpected fixture clock %d", now)
		}
		for i := 0; ; i++ {
			var c struct {
				Name string
				Data []byte
				Want string
			}
			if err := dec.Decode(&c); err == io.EOF && i > 0 {
				t.Logf("%d pinned TZif rows", i)
				return
			} else if err != nil {
				t.Fatal(err)
			}
			result, malformed := time.GoLeanTZif(c.Name, c.Data)
			got := "malformed"
			if !malformed {
				var zones, transitions []string
				for _, z := range result.Zones {
					zones = append(zones, fmt.Sprintf("%d:%d:%s", z.Offset, tzifBit(z.DST), octets(z.Name)))
				}
				for _, tx := range result.Transitions {
					transitions = append(transitions, fmt.Sprintf("%d:%d:%d:%d", tx.Seconds, tx.Zone, tzifBit(tx.Standard), tzifBit(tx.UTC)))
				}
				cache := "nil"
				if result.CacheZone == -2 {
					z := result.Synthesized
					cache = fmt.Sprintf("%d:%d:new:%d:%d:%s", result.CacheStart, result.CacheEnd, z.Offset, tzifBit(z.DST), octets(z.Name))
				} else if result.CacheZone >= 0 {
					cache = fmt.Sprintf("%d:%d:%d", result.CacheStart, result.CacheEnd, result.CacheZone)
				}
				got = strings.Join([]string{octets(result.Name), strings.Join(zones, ";"), strings.Join(transitions, ";"), octets(result.Extend), cache}, "|")
			}
			if got != c.Want {
				t.Fatalf("row %d, data %x: pinned %q, Lean %q", i, c.Data, got, c.Want)
			}
		}
	})
}

func tzifBit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func octets(s string) string {
	result := make([]string, len(s))
	for i, value := range []byte(s) {
		result[i] = strconv.Itoa(int(value))
	}
	return strings.Join(result, ",")
}
