package gob

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"testing"
)

func TestGoLeanSetTypeID(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	saved := idToTypeSlice
	defer func() { idToTypeSlice = saved }()
	file, err := os.Create(os.Getenv("GOLEAN_GOB_SET_TYPE_ID_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows := bufio.NewWriter(file)
	lengths := []int{0, 1, 7, 64, 130}
	spares := []int{0, 1, 3}
	type layout struct{ length, spare int }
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
	record := func(length, spare, tag int, initial typeId) {
		t.Helper()
		entries := tables[layout{length, spare}]
		idToTypeSlice = entries
		c := CommonType{Name: "new", Id: initial}
		var typ gobType
		switch tag {
		case -1:
			typ = (*CommonType)(nil)
		case 0:
			typ = &c
		case 1:
			typ = &gobEncoderType{CommonType: c}
		case 2:
			typ = &arrayType{CommonType: c}
		}
		panicked := func() (outcome bool) {
			defer func() { outcome = recover() != nil }()
			setTypeId(typ)
			return false
		}()
		if tag < 0 {
			if !panicked || len(idToTypeSlice) != length {
				t.Fatal("nil descriptor did not panic before changing the registry")
			}
			fmt.Fprintf(rows, "%d %d %d|panic %d\n", length, tag, initial, len(idToTypeSlice))
			return
		}
		wantID, wantLen, appended := initial, length, 0
		if initial == 0 {
			wantID, wantLen, appended = typeId(length), length+1, 1
		}
		if panicked || typ.id() != wantID || len(idToTypeSlice) != wantLen || typ.name() != "new" {
			t.Fatalf("length %d tag %d ID %d: unexpected result", length, tag, initial)
		}
		if appended == 1 && idToTypeSlice[length] != typ {
			t.Fatal("new registry entry does not contain the input descriptor")
		}
		for i, old := range entries {
			if idToTypeSlice[i] != old || old.id() != typeId(i) || old.name() != "old" {
				t.Fatalf("setTypeId changed registry prefix at %d", i)
			}
		}
		fmt.Fprintf(rows, "%d %d %d|%d %d %d\n", length, tag, initial, typ.id(), len(idToTypeSlice), appended)
	}
	for _, length := range lengths {
		for _, spare := range spares {
			record(length, spare, -2, 0)
			record(length, spare, -1, 0)
			for tag := range 3 {
				for _, initial := range []typeId{0, 1, -1, math.MinInt32, math.MaxInt32} {
					record(length, spare, tag, initial)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			id := typeId(random.Uint32())
			if i%2 == 0 {
				id = 0
			}
			record(lengths[random.IntN(len(lengths))], spares[random.IntN(len(spares))], random.IntN(3), id)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
