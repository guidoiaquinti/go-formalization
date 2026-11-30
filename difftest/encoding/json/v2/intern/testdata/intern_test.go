package json

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"testing"
	"unsafe"
)

func TestGoLeanIntern(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_JSONV2_INTERN"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var r struct {
			Lo, Hi             uint32
			Enabled            bool
			Current, Old, Want string
		}
		if err := dec.Decode(&r); err == io.EOF && i == 60336 {
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		var buffer stringCache
		var cache *stringCache
		if r.Enabled {
			cache = &buffer
		}
		firstInput, secondInput := []byte(r.Old), []byte(r.Current)
		old := makeString(cache, firstInput)
		for j := range firstInput {
			firstInput[j] ^= 0xff
		}
		if old != r.Old {
			t.Fatalf("row %d: initial result aliased input", i)
		}
		slot := func(cache *stringCache, got string) int {
			if cache == nil || len(got) < 2 || len(got) > 256 {
				return -1
			}
			found := -1
			for j, s := range cache {
				if s == got {
					if found >= 0 {
						t.Fatalf("row %d: duplicate cache entry", i)
					}
					found = j
				}
			}
			if found < 0 {
				t.Fatalf("row %d: cache lost eligible value", i)
			}
			return found
		}
		beforeSlot := slot(cache, old)
		before := buffer
		made := makeString(cache, secondInput)
		for j := range secondInput {
			secondInput[j] ^= 0xff
		}
		if made != r.Current {
			t.Fatalf("row %d: current result aliased input", i)
		}
		afterSlot := slot(cache, made)
		for j, v := range before {
			if j != afterSlot && buffer[j] != v {
				t.Fatalf("row %d: unrelated cache slot %d changed", i, j)
			}
		}
		hit := afterSlot >= 0 && unsafe.StringData(before[afterSlot]) == unsafe.StringData(made)
		formatSlot := func(i int) string {
			if i < 0 {
				return "-"
			}
			return strconv.Itoa(i)
		}
		got := fmt.Sprintf("%d|%s|%s|%t", hash64(r.Lo, r.Hi), formatSlot(beforeSlot), formatSlot(afterSlot), hit)
		if got != r.Want {
			t.Fatalf("row %d: Go %q, Lean %q", i, got, r.Want)
		}
	}
}
