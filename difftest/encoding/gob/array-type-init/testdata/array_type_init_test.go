package gob

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanArrayTypeInit(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	original := idToTypeSlice
	defer func() {
		clear(idToTypeSlice[len(original):])
		idToTypeSlice = original
	}()

	var rows strings.Builder
	for nameIndex, name := range []string{"", "array", "Ω"} {
		for _, preassigned := range []bool{false, true} {
			for _, element := range []typeId{tInt, tString, 0} {
				for _, length := range []int{0, 1, 2, 9, 10, 99, 100, 255, 256, 4096} {
					array := newArrayType(name)
					if preassigned {
						setTypeId(array)
						array.Elem, array.Len = tBool, 3
					}
					oldId, oldElement, oldLength := array.Id, array.Elem, array.Len
					next := len(idToTypeSlice)
					wantID, installed := oldId, 0
					if !preassigned {
						wantID, installed = typeId(next), 1
					}
					elem, self := element.gobType(), 0
					wantElement := element
					if element == 0 {
						elem, self, wantElement = array, 1, wantID
					}
					array.init(elem, length)
					if array.Id != wantID || array.Elem != wantElement || array.Len != length || array.Name != name ||
						len(idToTypeSlice) != next+installed || idToTypeSlice[wantID] != array {
						t.Fatalf("name=%q preassigned=%t self=%d extent=%d: descriptor=%+v registry=%d",
							name, preassigned, self, length, array, len(idToTypeSlice))
					}
					fmt.Fprintf(&rows, "%d %d %d %d %d %d %d %d|%d %d %d %d;%s;\n",
						nameIndex, oldId, next, oldElement, oldLength, self, element, length,
						array.Id, array.Elem, array.Len, len(idToTypeSlice)-next, array.Name)
				}
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_ARRAY_INIT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
