package jsontext

import (
	"encoding/gob"
	"os"
	"runtime"
	"runtime/debug"
	"testing"
)

func TestGoLeanGetObjectMembers(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_GET_OBJECT_MEMBERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct{ Mode, Capacity, Length int }
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60020 {
		t.Fatalf("got %d rows", len(rows))
	}

	// Keep seeded entries on the same P and prevent automatic eviction.
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	storage := make([]objectMember, 2048)
	marker := []byte("member")
	for i, r := range rows {
		var supplied []objectMember
		if r.Mode == 2 {
			cells := storage[:r.Capacity]
			for j := range cells {
				cells[j] = objectMember{name: marker, buffer: marker}
			}
			supplied = cells[:r.Length:r.Capacity]
		}
		if r.Mode != 0 {
			objectMemberPool.Put(&supplied)
		}
		got := getObjectMembers()
		if got == nil || (got == &supplied) != (r.Mode != 0) ||
			(*got == nil) != (r.Mode != 2) || len(*got) != 0 || cap(*got) != r.Capacity {
			t.Fatalf("row %d %+v: unexpected pointer or slice header", i, r)
		}
		cells := (*got)[:r.Capacity]
		if r.Capacity > 0 && &cells[0] != &storage[0] {
			t.Fatalf("row %d: backing storage changed", i)
		}
		for j, cell := range cells {
			if len(cell.name) != len(marker) || len(cell.buffer) != len(marker) ||
				&cell.name[0] != &marker[0] || &cell.buffer[0] != &marker[0] {
				t.Fatalf("row %d: slot %d changed", i, j)
			}
		}
	}
	t.Logf("%d cases passed", len(rows))
}
