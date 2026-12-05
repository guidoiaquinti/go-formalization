package gob

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanStructTypeString(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	original := idToTypeSlice
	defer func() {
		clear(idToTypeSlice[len(original):])
		idToTypeSlice = original
	}()

	var layouts [][]int
	layouts = append(layouts, nil)
	for one := range 4 {
		layouts = append(layouts, []int{one})
		for two := range 4 {
			layouts = append(layouts, []int{one, two})
		}
	}
	var rows strings.Builder
	var absent *structType
	if got := absent.string(); got != "<nil>" {
		t.Fatalf("nil descriptor: got %q", got)
	}
	fmt.Fprintf(&rows, "-1|:%s\n", absent.string())

	for names, pair := range [][2]string{{"Root", "Child"}, {"同", "同"}, {"", ""}} {
		for _, rootRefs := range layouts {
			for _, childRefs := range layouts {
				root, child := newStructType(pair[0]), newStructType(pair[1])
				nodes := [4]typeId{root.Id, child.Id, tInt, tString}
				assign := func(desc *structType, names [2]string, refs []int) [2]int {
					indexes := [2]int{}
					for i, index := range refs {
						desc.Field = append(desc.Field, fieldType{Name: names[i], Id: nodes[index]})
						indexes[i] = index
					}
					return indexes
				}
				rootFields := assign(root, [2]string{"First", "節"}, rootRefs)
				childFields := assign(child, [2]string{"Z", "A"}, childRefs)
				got := root.string()
				if again := root.string(); again != got {
					t.Fatalf("names %d root %v child %v: formatting retained seen state", names, rootRefs, childRefs)
				}
				if len(rootRefs) == 0 && got != pair[0]+" = struct { }" {
					t.Fatalf("empty struct: got %q", got)
				}
				fmt.Fprintf(&rows, "%d %d %d %d %d %d %d|:%s\n", names, len(rootRefs), rootFields[0],
					rootFields[1], len(childRefs), childFields[0], childFields[1], got)
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_STRUCT_DISPLAY"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
