package gob

import (
	"fmt"
	"maps"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanMapTypeSafeString(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	original := idToTypeSlice
	defer func() {
		clear(idToTypeSlice[len(original):])
		idToTypeSlice = original
	}()

	var rows strings.Builder
	names := [][2]string{{"Root", "Child"}, {"同", "同"}, {"", ""}}
	for profile := range 256 {
		nameIndex := profile % len(names)
		pair := names[nameIndex]
		root, child := newMapType(pair[0]), newMapType(pair[1])
		setTypeId(root)
		setTypeId(child)
		nodes := [4]gobType{root, child, tInt.gobType(), tString.gobType()}
		rootKey, rootElem, childKey, childElem := profile%4, profile/4%4, profile/16%4, profile/64
		root.init(nodes[rootKey], nodes[rootElem])
		child.init(nodes[childKey], nodes[childElem])
		keys := [4]typeId{root.Id, child.Id, tInt, -1}
		render := func(state map[typeId]bool) string {
			var out strings.Builder
			for _, key := range keys {
				switch value, present := state[key]; {
				case !present:
					out.WriteByte('0')
				case !value:
					out.WriteByte('1')
				default:
					out.WriteByte('2')
				}
			}
			return out.String()
		}
		for code := range 81 {
			digits := code
			seen := make(map[typeId]bool)
			var arguments [4]int
			for index, key := range keys {
				arguments[index] = digits % 3
				digits /= 3
				if arguments[index] > 0 {
					seen[key] = arguments[index] == 2
				}
			}
			expected := maps.Clone(seen)
			if !expected[root.Id] {
				expected[root.Id] = true
				if rootKey == 1 || rootElem == 1 {
					expected[child.Id] = true
				}
			}
			got := root.safeString(seen)
			if !maps.Equal(seen, expected) {
				t.Fatalf("profile %d map %v: got state %v, want %v", profile, arguments, seen, expected)
			}
			after := render(seen)
			again := root.safeString(seen)
			if again != root.Name || !maps.Equal(seen, expected) {
				t.Fatalf("profile %d repeat: got %q and state %v", profile, again, seen)
			}
			fmt.Fprintf(&rows, "%d %d %d %d %d %d %d %d %d|%s;%s;%s;%s\n",
				nameIndex, rootKey, rootElem, childKey, childElem, arguments[0], arguments[1],
				arguments[2], arguments[3], got, after, again, render(seen))
		}
		if profile < len(names) {
			func() {
				defer func() {
					if _, ok := recover().(runtime.Error); !ok {
						t.Fatalf("profile %d: wanted a runtime panic with nil seen map", profile)
					}
					fmt.Fprintf(&rows, "%d %d %d %d %d -1|panic\n",
						nameIndex, rootKey, rootElem, childKey, childElem)
				}()
				root.safeString(nil)
			}()
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_MAP_SAFE_DISPLAY"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
