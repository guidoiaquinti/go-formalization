package gob

import "testing"

func TestGoLeanReviewMapTypeInit(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()

	original := idToTypeSlice
	defer func() {
		clear(idToTypeSlice[len(original):])
		idToTypeSlice = original
	}()

	receiver, child := newMapType("Ω"), newMapType("child")
	receiverID := typeId(len(original))
	receiver.init(receiver, child)
	if receiver.Id != receiverID || receiver.Key != receiverID || receiver.Elem != 0 ||
		receiver.Name != "Ω" || child.Id != 0 ||
		len(idToTypeSlice) != len(original)+1 || idToTypeSlice[receiverID] != receiver {
		t.Fatal("fresh receiver did not register before reading its own key and the staged child ID")
	}

	child.init(tInt.gobType(), tString.gobType())
	receiver.init(tString.gobType(), child)
	if receiver.Id != receiverID || receiver.Key != tString || receiver.Elem != child.Id ||
		receiver.Name != "Ω" || child.Id != receiverID+1 ||
		len(idToTypeSlice) != len(original)+2 ||
		idToTypeSlice[receiverID] != receiver || idToTypeSlice[child.Id] != child {
		t.Fatal("reinitialization did not preserve the receiver slot and copy the new child IDs")
	}
}
