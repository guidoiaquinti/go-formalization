package gob

import (
	"bufio"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"testing"
)

func TestGoLeanGobCommonType(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_COMMON_TYPE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	emit := func(old, new typeId, mode int, raw []byte) {
		t.Helper()
		name := string(raw)
		value := CommonType{Name: name, Id: old}
		var seen map[typeId]bool
		switch mode {
		case 1:
			seen = map[typeId]bool{}
		case 2:
			seen = map[typeId]bool{old: false}
		case 3:
			seen = map[typeId]bool{old: true, old + 1: false}
		}
		before := maps.Clone(seen)
		id, n, s, safe := value.id(), value.name(), value.string(), value.safeString(seen)
		value.setId(new)
		sameMap := maps.Equal(seen, before)
		if id != old || n != name || s != name || safe != name || value.Id != new || value.Name != name || !sameMap {
			t.Fatalf("CommonType state differed for old=%d assigned=%d map=%d name=%x", old, new, mode, raw)
		}
		fmt.Fprintf(rows, "%d %d %d", old, new, mode)
		for _, b := range raw {
			fmt.Fprintf(rows, " %d", b)
		}
		fmt.Fprintf(rows, "|%d|%x|%x|%x|%d|%x|%t\n", id, n, s, safe, value.Id, value.Name, sameMap)
	}
	edgeIDs := []typeId{math.MinInt32, -1, 0, 1, 63, 64, math.MaxInt32}
	edgeNames := []string{"", "type", "pkg.Type", "périphérique", "日本語", "line\nbreak", "\xff\x00\x80"}
	for _, old := range edgeIDs {
		for _, new := range edgeIDs {
			for _, name := range edgeNames {
				for mode := range 4 {
					emit(old, new, mode, []byte(name))
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			data := make([]byte, rng.IntN(33))
			for j := range data {
				data[j] = byte(rng.Uint32())
			}
			emit(typeId(rng.Uint32()), typeId(rng.Uint32()), i%4, data)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
