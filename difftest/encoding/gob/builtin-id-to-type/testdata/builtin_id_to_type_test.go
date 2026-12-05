package gob

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanBuiltinIDToType(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_GOB_BUILTIN_ID_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows := bufio.NewWriter(file)
	snapshot := builtinIdToTypeSlice
	identities := make(map[gobType]int)
	fields := make([]string, len(snapshot))
	for i, entry := range snapshot {
		token := -1
		if entry != nil {
			if prior, seen := identities[entry]; seen {
				token = prior
			} else {
				token = i
				identities[entry] = token
			}
		}
		fields[i] = strconv.Itoa(token)
	}
	if _, err := fmt.Fprintln(rows, strings.Join(fields, " ")); err != nil {
		t.Fatal(err)
	}
	record := func(id typeId) {
		t.Helper()
		var want gobType
		if id >= 0 && int64(id) < int64(len(snapshot)) {
			want = snapshot[id]
		}
		got := builtinIdToType(id)
		if got != want {
			t.Fatalf("builtinIdToType(%d) returned %p, want original slot %p", id, got, want)
		}
		token := -1
		if got != nil {
			token = identities[got]
		}
		if _, err := fmt.Fprintf(rows, "%d|%d\n", id, token); err != nil {
			t.Fatal(err)
		}
	}
	for id := typeId(-32768); id <= 32767; id++ {
		record(id)
	}
	for _, id := range []typeId{math.MinInt32, math.MinInt32 + 1, math.MaxInt32 - 1, math.MaxInt32} {
		record(id)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			record(typeId(random.Uint32()))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
