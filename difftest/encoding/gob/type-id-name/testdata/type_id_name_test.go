package gob

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"testing"
)

func TestGoLeanTypeIDName(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	saved := idToTypeSlice
	defer func() { idToTypeSlice = saved }()
	file, err := os.Create(os.Getenv("GOLEAN_GOB_TYPE_ID_NAME_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows := bufio.NewWriter(file)
	record := func(id typeId, mode int, name string) {
		t.Helper()
		base := CommonType{Name: name, Id: 31}
		var descriptor gobType
		switch mode {
		case 0:
			descriptor = &base
		case 1:
			descriptor = &gobEncoderType{CommonType: base}
		case 2:
			descriptor = &arrayType{CommonType: base, Len: 2}
		case 4:
			descriptor = (*CommonType)(nil)
		}
		idToTypeSlice = []gobType{
			&CommonType{Name: "zero"},
			descriptor,
			&CommonType{Name: "other", Id: 31},
			&CommonType{Name: "tail"},
		}
		got, panicked := func() (value string, didPanic bool) {
			defer func() { didPanic = recover() != nil }()
			return id.name(), false
		}()
		want := "<nil>"
		switch id {
		case 1:
			if mode < 3 {
				want = name
			}
		case 2:
			want = "other"
		case 3:
			want = "tail"
		}
		if panicked != (id == 1 && mode == 4) || !panicked && got != want {
			t.Fatalf("id=%d mode=%d name=%q: got %q with panic=%t, want %q", id, mode, name, got, panicked, want)
		}
		fmt.Fprintf(rows, "%d %d", id, mode)
		for i := range len(name) {
			fmt.Fprintf(rows, " %d", name[i])
		}
		if panicked {
			fmt.Fprintln(rows, "|panic")
			return
		}
		fmt.Fprint(rows, "|bytes")
		for i := range len(got) {
			fmt.Fprintf(rows, " %d", got[i])
		}
		fmt.Fprintln(rows)
	}
	ids := []typeId{math.MinInt32, -1, 0, 1, 2, 3, 4, math.MaxInt32}
	for _, name := range []string{"", "<nil>", " x ", "a\x00b", "é", "🪿", "\xff\xc0\x80"} {
		for _, id := range ids {
			for mode := range 5 {
				record(id, mode, name)
			}
		}
	}
	for value := range 256 {
		record(1, value%3, string([]byte{byte(value)}))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			name := make([]byte, random.IntN(33))
			for j := range name {
				name[j] = byte(random.Uint64())
			}
			id := typeId(1)
			if i%2 == 0 {
				id = ids[random.IntN(len(ids))]
			}
			record(id, random.IntN(5), string(name))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
