package gob

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTypeIDGobType(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	saved := idToTypeSlice
	defer func() { idToTypeSlice = saved }()

	descriptors := []gobType{nil, &CommonType{Id: 7}, &CommonType{Id: 7}, (*CommonType)(nil)}
	var rows strings.Builder
	record := func(id typeId, codes []int) {
		t.Helper()
		want := 0
		if id > 0 && int(id) < len(codes) {
			want = codes[id]
		}
		got := id.gobType()
		if got != descriptors[want] {
			t.Fatalf("receiver %d with codes %v selected the wrong descriptor", id, codes)
		}
		fmt.Fprint(&rows, id)
		for _, code := range codes {
			fmt.Fprintf(&rows, " %d", code-1)
		}
		fmt.Fprintf(&rows, "|%d\n", want-1)
	}
	for n := 0; n <= 4; n++ {
		for profile := 0; profile < 1<<(2*n); profile++ {
			codes := make([]int, n)
			idToTypeSlice = make([]gobType, n)
			for i := range codes {
				codes[i] = (profile >> (2 * i)) & 3
				idToTypeSlice[i] = descriptors[codes[i]]
			}
			for id := -2; id <= n+1; id++ {
				record(typeId(id), codes)
			}
			record(math.MinInt32, codes)
			record(math.MaxInt32, codes)
			for i, code := range codes {
				if idToTypeSlice[i] != descriptors[code] {
					t.Fatalf("registry slot %d changed", i)
				}
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_TYPE_ID_GOB_TYPE_ROWS"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
