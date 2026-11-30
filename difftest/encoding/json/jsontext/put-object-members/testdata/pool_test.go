package jsontext

import (
	"bytes"
	"encoding/gob"
	"os"
	"runtime"
	"runtime/debug"
	"testing"
)

func TestGoLeanPutObjectMembers(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_PUT_OBJECT_MEMBERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Capacity, Length, Cleared int
		Pooled                    bool
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60024 {
		t.Fatalf("got %d rows", len(rows))
	}

	// Observe the pool immediately on a single P in this isolated test run.
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	storage := make([]objectMember, 2048)
	member := objectMember{name: []byte("name"), buffer: []byte("buffer")}
	for i, r := range rows {
		cells := storage[:r.Capacity]
		for j := range cells {
			cells[j] = member
		}
		members := cells[:r.Length:r.Capacity]
		putObjectMembers(&members)
		got := objectMemberPool.Get().(*[]objectMember)
		if (got == &members) != r.Pooled || len(members) != r.Length || cap(members) != r.Capacity {
			t.Fatalf("row %d %+v: unexpected insertion or slice header", i, r)
		}
		for j, cell := range cells {
			if j < r.Cleared {
				if cell.name != nil || cell.buffer != nil {
					t.Fatalf("row %d: slot %d retained a reference", i, j)
				}
			} else if !bytes.Equal(cell.name, member.name) || !bytes.Equal(cell.buffer, member.buffer) {
				t.Fatalf("row %d: slot %d changed", i, j)
			}
		}
	}
	t.Logf("%d cases passed", len(rows))
}
