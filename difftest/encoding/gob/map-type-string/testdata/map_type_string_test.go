package gob

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanMapTypeString(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	original := idToTypeSlice
	defer func() {
		clear(idToTypeSlice[len(original):])
		idToTypeSlice = original
	}()

	var rows strings.Builder
	for names, pair := range [][2]string{{"Root", "Child"}, {"同", "同"}, {"", ""}} {
		for profile := range 256 {
			root, child := newMapType(pair[0]), newMapType(pair[1])
			setTypeId(root)
			setTypeId(child)
			nodes := [4]gobType{root, child, tInt.gobType(), tString.gobType()}
			rootKey, rootElem, childKey, childElem := profile%4, profile/4%4, profile/16%4, profile/64
			root.init(nodes[rootKey], nodes[rootElem])
			child.init(nodes[childKey], nodes[childElem])
			got := root.string()
			if again := root.string(); again != got {
				t.Fatalf("profile %d %d retained seen state: %q, then %q", names, profile, got, again)
			}
			fmt.Fprintf(&rows, "%d %d %d %d %d|%s\n", names, rootKey, rootElem, childKey, childElem, got)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_MAP_DISPLAY"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
