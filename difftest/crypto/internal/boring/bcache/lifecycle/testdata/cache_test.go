package bcache

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
	"unsafe"
)

type lifecycleOperation struct {
	Code, Key, Value int
}

type lifecycleScenario struct {
	Steps []lifecycleOperation
	Want  string
}

var lifecycleRegistered, lifecycleSlot Cache[int, int]

func init() {
	lifecycleRegistered.Register()
	registerCache(unsafe.Pointer(&lifecycleSlot.ptable))
}

// Pointer identity is the only key property. Count colliders in the same
// bucket as nil while preserving the backing allocation throughout the test.
func lifecycleKeys() []*int {
	arena := make([]int, cacheSize*1004)
	keys := []*int{nil}
	for i := range arena {
		p := &arena[i]
		if uintptr(unsafe.Pointer(p))%cacheSize == 0 {
			keys = append(keys, p)
		}
	}
	return keys
}

func lifecycleTrace(c *Cache[int, int], steps []lifecycleOperation, keys, values []*int) string {
	tables := make(map[*cacheTable[int, int]]int)
	var output []string
	for _, step := range steps {
		var found int
		switch step.Code {
		case 0:
			c.Clear()
		case 1:
			if p := c.Get(keys[step.Key]); p != nil {
				found = *p
			}
		case 2:
			c.Put(keys[step.Key], values[step.Value])
		case 3:
			c.table()
		case 6:
			runtime.GC()
		}
		live := c.ptable.Load()
		var count int
		if live != nil {
			if tables[live] == 0 {
				tables[live] = len(tables) + 1
			}
			for node := live[0].Load(); node != nil; node = node.next {
				count++
			}
		}
		output = append(output, fmt.Sprintf("%d,%d,%d", tables[live], count, found))
	}
	return strings.Join(output, "|")
}

func TestGoLeanBoringCache(t *testing.T) {
	// Only the explicit collection operations should clear registered slots.
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	keys := lifecycleKeys()
	if len(keys) < 1004 {
		t.Fatalf("insufficient bucket colliders: %d", len(keys))
	}
	values := make([]*int, 10)
	for i := 1; i < len(values); i++ {
		values[i] = new(int)
		*values[i] = i
	}

	file, err := os.Open(os.Getenv("GOLEAN_BORING_CACHE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var s lifecycleScenario
		if err := decoder.Decode(&s); err != nil {
			if err == io.EOF {
				t.Logf("%d pinned cache traces", i)
				return
			}
			t.Fatal(err)
		}
		c := new(Cache[int, int])
		switch s.Steps[0].Code {
		case 4:
			c = &lifecycleRegistered
		case 5:
			c = &lifecycleSlot
		}
		if got := lifecycleTrace(c, s.Steps, keys, values); got != s.Want {
			t.Fatalf("scenario %d: got %q, want %q", i, got, s.Want)
		}
	}
}
