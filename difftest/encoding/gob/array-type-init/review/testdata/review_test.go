package gob

import "testing"

func TestGoLeanReviewArrayTypeInit(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()

	original := idToTypeSlice
	defer func() {
		clear(idToTypeSlice[len(original):])
		idToTypeSlice = original
	}()

	array := newArrayType("Ω")
	id := typeId(len(original))
	array.init(array, 19)
	if array.Id != id || array.Elem != id || array.Len != 19 || array.Name != "Ω" {
		t.Fatalf("self-initialization = %+v, want ID and element %d with length 19 and name Ω", array, id)
	}
	if len(idToTypeSlice) != len(original)+1 || idToTypeSlice[id] != array {
		t.Fatal("self-initialization failed to register the original descriptor exactly once")
	}

	array.init(tInt.gobType(), 4)
	if array.Id != id || array.Elem != tInt || array.Len != 4 || array.Name != "Ω" {
		t.Fatalf("reinitialization = %+v, want retained ID %d with integer element and length 4", array, id)
	}
	if len(idToTypeSlice) != len(original)+1 || idToTypeSlice[id] != array {
		t.Fatal("reinitialization changed registry size or descriptor identity")
	}
}
