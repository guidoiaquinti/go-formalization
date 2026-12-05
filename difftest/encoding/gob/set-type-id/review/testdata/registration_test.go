package gob

import (
	"runtime"
	"testing"
)

func TestGoLeanSetTypeIDReview(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	saved := idToTypeSlice
	defer func() { idToTypeSlice = saved }()

	idToTypeSlice = nil
	zero := &gobEncoderType{CommonType{Name: "original"}}
	setTypeId(zero)
	if zero.Id != 0 || len(idToTypeSlice) != 1 || idToTypeSlice[0] != zero {
		t.Fatal("empty registry assigned the wrong ID or pointer")
	}
	setTypeId(zero)
	if zero.Id != 1 || len(idToTypeSlice) != 2 || idToTypeSlice[0] != zero ||
		idToTypeSlice[1] != zero || idToTypeSlice[0].id() != 1 {
		t.Fatal("a second zero-ID call did not append the same pointer and update its ID")
	}
	setTypeId(zero)
	if len(idToTypeSlice) != 2 || zero.Id != 1 || zero.Name != "original" {
		t.Fatal("nonzero assigned ID did not prevent registration")
	}

	nonzero := &CommonType{Name: "negative", Id: -1}
	setTypeId(nonzero)
	if nonzero.Id != -1 || nonzero.Name != "negative" || len(idToTypeSlice) != 2 {
		t.Fatal("negative nonzero ID was treated as unassigned")
	}
	array := &arrayType{CommonType: CommonType{Name: "array"}, Elem: 4, Len: 2}
	setTypeId(array)
	if array.Id != 2 || array.Name != "array" || array.Elem != 4 || array.Len != 2 ||
		len(idToTypeSlice) != 3 || idToTypeSlice[2] != array {
		t.Fatal("array descriptor or registry identity changed unexpectedly")
	}

	for _, descriptor := range []gobType{nil, (*gobEncoderType)(nil)} {
		var failure any
		func() {
			defer func() { failure = recover() }()
			setTypeId(descriptor)
		}()
		if _, ok := failure.(runtime.Error); !ok || len(idToTypeSlice) != 3 ||
			idToTypeSlice[0] != zero || idToTypeSlice[1] != zero || idToTypeSlice[2] != array {
			t.Fatalf("nil descriptor %T did not panic before altering the registry", descriptor)
		}
	}
	t.Log("seven independent registry transition and panic calls passed")
}
