package gob

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanSliceTypeInit(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	original := idToTypeSlice
	defer func() {
		clear(idToTypeSlice[len(original):])
		idToTypeSlice = original
	}()

	var rows strings.Builder
	for nameIndex, name := range []string{"", "slice", "Ω", "[]int", "same as element"} {
		for state, oldElement := range []typeId{0, 0, tBool, tString} {
			for kind := range 6 {
				receiver := newSliceType(name)
				if state != 0 {
					setTypeId(receiver)
					receiver.Elem = oldElement
				}
				var elem gobType
				switch kind {
				case 0:
					elem = receiver
				case 1:
					elem = tInt.gobType()
				case 2:
					elem = tString.gobType()
				case 3:
					elem = newSliceType(name)
				case 4:
					elem = &structType{CommonType: CommonType{Name: name}}
				case 5:
					child := newSliceType(name)
					child.init(tBool.gobType())
					elem = child
				}

				oldID, beforeElemID, next := receiver.Id, elem.id(), len(idToTypeSlice)
				wantID, appended := oldID, 0
				if oldID == 0 {
					wantID, appended = typeId(next), 1
				}
				wantElemID, self := beforeElemID, 0
				switch {
				case elem == receiver:
					wantElemID, self = wantID, 1
				case beforeElemID == 0:
					wantElemID = typeId(next + appended)
					appended++
				}

				receiver.init(elem)
				if receiver.Id != wantID || receiver.Elem != wantElemID || receiver.Name != name ||
					elem.id() != wantElemID || len(idToTypeSlice) != next+appended ||
					idToTypeSlice[wantID] != receiver || idToTypeSlice[wantElemID] != elem {
					t.Fatalf("name=%q state=%d kind=%d: receiver=%+v element=%d registry growth=%d",
						name, state, kind, receiver, elem.id(), len(idToTypeSlice)-next)
				}
				fmt.Fprintf(&rows, "%d %d %d %d %d %d|%d %d %d;%s;\n",
					nameIndex, oldID, next, oldElement, self, beforeElemID,
					receiver.Id, receiver.Elem, len(idToTypeSlice)-next, receiver.Name)
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_SLICE_INIT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
