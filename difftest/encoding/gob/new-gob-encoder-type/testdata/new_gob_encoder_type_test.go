package gob

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
)

func TestGoLeanNewGobEncoderType(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	saved := idToTypeSlice
	defer func() { idToTypeSlice = saved }()

	file, err := os.Create(os.Getenv("GOLEAN_GOB_NEW_GOB_ENCODER_TYPE_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows := bufio.NewWriter(file)
	lengths := []int{0, 1, 7, 64, 130}
	spares := []int{0, 1, 3}
	type layout struct {
		length, spare int
	}
	tables := make(map[layout][]gobType)
	for _, length := range lengths {
		for _, spare := range spares {
			entries := make([]gobType, length, length+spare)
			for i := range entries {
				entries[i] = &CommonType{Id: typeId(i), Name: "old"}
			}
			tables[layout{length, spare}] = entries
		}
	}
	record := func(name string, length, spare int) {
		t.Helper()
		entries := tables[layout{length, spare}]
		idToTypeSlice = entries
		first := newGobEncoderType(name)
		second := newGobEncoderType(name)
		if first == second || first.Name != name || second.Name != name ||
			first.Id != typeId(length) || second.Id != typeId(length+1) ||
			len(idToTypeSlice) != length+2 ||
			idToTypeSlice[length] != first || idToTypeSlice[length+1] != second {
			t.Fatalf("length=%d spare=%d: constructor returned incorrect descriptors or registry entries", length, spare)
		}
		for i, old := range entries {
			if idToTypeSlice[i] != old || old.id() != typeId(i) || old.name() != "old" {
				t.Fatalf("constructor changed registry prefix at %d", i)
			}
		}

		fmt.Fprint(rows, length)
		for i := range len(name) {
			fmt.Fprint(rows, " ", name[i])
		}
		fmt.Fprintf(rows, "|%d %d %d 1", first.Id, second.Id, len(idToTypeSlice))
		for i := range len(first.Name) {
			fmt.Fprint(rows, " ", first.Name[i])
		}
		fmt.Fprintln(rows)
		first.Name += "!"
		if idToTypeSlice[length].name() != name+"!" || second.Name != name {
			t.Fatal("returned descriptor lost its registry alias or shared storage with the second result")
		}
	}
	for _, name := range []string{"", "Encoder", "go/shape", " name ", "a\x00b", "a\n\tb", "節", "é", "e\u0301", "🙂", "\xff\xfe", "\xc0\x80"} {
		for _, length := range lengths {
			for _, spare := range spares {
				record(name, length, spare)
			}
		}
	}
	for b := range 256 {
		record(string([]byte{byte(b)}), 7, 1)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			name := make([]byte, random.IntN(33))
			for i := range name {
				name[i] = byte(random.Uint64())
			}
			record(string(name), lengths[random.IntN(len(lengths))], spares[random.IntN(len(spares))])
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
