package gob

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTypeIDString(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	original := idToTypeSlice
	defer func() {
		clear(idToTypeSlice[len(original):])
		idToTypeSlice = original
	}()

	var rows strings.Builder
	for nameIndex, name := range []string{"", "Plain", "節", "<nil>"} {
		for _, length := range []int{0, 1, 2, 9, 10, 99, 100, 256} {
			common := &CommonType{Name: name}
			setTypeId(common)
			hole := typeId(len(idToTypeSlice))
			idToTypeSlice = append(idToTypeSlice, nil)
			array := newArrayType(name)
			array.init(tInt.gobType(), length)
			slice := newSliceType(name)
			slice.init(tString.gobType())
			mapDesc := newMapType(name)
			mapDesc.init(tInt.gobType(), tString.gobType())

			want := map[typeId]string{
				common.Id: name, array.Id: fmt.Sprintf("[%d]int", length),
				slice.Id: "[]string", mapDesc.Id: "map[int]string",
				tInt: "int", tString: "string",
			}
			for _, id := range []typeId{
				common.Id, array.Id, slice.Id, mapDesc.Id, tInt, tString,
				hole, 0, -1, math.MinInt32, typeId(len(idToTypeSlice)), math.MaxInt32,
			} {
				expected, ok := want[id]
				if !ok {
					expected = "<nil>"
				}
				got := id.string()
				if got != expected {
					t.Fatalf("type ID %d: got %q, want %q", id, got, expected)
				}
				fmt.Fprintf(&rows, "%d %d %d %d %d %d %d %d %d|:%s\n",
					id, nameIndex, length, common.Id, array.Id, slice.Id, mapDesc.Id, tInt, tString, got)
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_TYPE_ID_STRING"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
