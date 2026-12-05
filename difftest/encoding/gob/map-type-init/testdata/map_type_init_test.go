package gob

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanMapTypeInit(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	original := idToTypeSlice
	defer func() {
		clear(idToTypeSlice[len(original):])
		idToTypeSlice = original
	}()

	var rows strings.Builder
	for nameIndex, name := range []string{"", "map", "Ω", "map[int]string", "same as child"} {
		for state, fields := range [][2]typeId{{0, 0}, {0, 0}, {tBool, tString}, {tInt, tBool}} {
			for keyKind := range 5 {
				for elemKind := range 5 {
					receiver := newMapType(name)
					if state != 0 {
						setTypeId(receiver)
						receiver.Key, receiver.Elem = fields[0], fields[1]
					}
					staged := newMapType(name)
					child := newMapType(name)
					child.init(tBool.gobType(), tString.gobType())
					descriptors := [5]gobType{receiver, tInt.gobType(), tString.gobType(), child, staged}
					key, elem := descriptors[keyKind], descriptors[elemKind]
					oldID, beforeKey, beforeElem, next := receiver.Id, key.id(), elem.id(), len(idToTypeSlice)
					wantID, appended := oldID, 0
					if oldID == 0 {
						wantID, appended = typeId(next), 1
					}
					wantKey, wantElem, keySelf, elemSelf := beforeKey, beforeElem, 0, 0
					if key == receiver {
						wantKey, keySelf = wantID, 1
					}
					if elem == receiver {
						wantElem, elemSelf = wantID, 1
					}

					receiver.init(key, elem)
					if receiver.Name != name || receiver.Id != wantID || receiver.Key != wantKey ||
						receiver.Elem != wantElem || key.id() != wantKey || elem.id() != wantElem ||
						len(idToTypeSlice) != next+appended || idToTypeSlice[wantID] != receiver {
						t.Fatalf("name=%q state=%d key=%d elem=%d: receiver=%+v registry growth=%d",
							name, state, keyKind, elemKind, receiver, len(idToTypeSlice)-next)
					}
					fmt.Fprintf(&rows, "%d %d %d %d %d %d %d %d %d|%d %d %d %d;%s;\n",
						nameIndex, oldID, next, fields[0], fields[1], keySelf, beforeKey, elemSelf, beforeElem,
						receiver.Id, receiver.Key, receiver.Elem, len(idToTypeSlice)-next, receiver.Name)
				}
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_MAP_INIT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
