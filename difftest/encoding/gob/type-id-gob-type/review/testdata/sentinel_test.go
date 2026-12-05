package gob

import (
	"math"
	"testing"
)

func TestGoLeanTypeIDGobTypeReview(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	saved := idToTypeSlice
	defer func() { idToTypeSlice = saved }()

	zero := &CommonType{Name: "zero slot"}
	active := &CommonType{Name: "active slot", Id: 57}
	equal := &CommonType{Name: "active slot", Id: 57}
	var typedNil *gobEncoderType
	idToTypeSlice = []gobType{zero, active, typedNil, nil, equal}
	check := func(id typeId, want gobType) {
		t.Helper()
		if got := id.gobType(); got != want {
			t.Fatalf("typeId(%d).gobType() = %T %p, want %T %p", id, got, got, want, want)
		}
	}
	check(0, nil)
	if idToType(0) != zero || builtinIdToType(1) == active {
		t.Fatal("sentinel fixture did not distinguish method, active registry, and builtin registry")
	}
	check(1, active)
	check(2, typedNil)
	check(3, nil)
	check(4, equal)
	check(5, nil)
	check(-1, nil)
	check(math.MinInt32, nil)
	check(math.MaxInt32, nil)
	idToTypeSlice = nil
	check(1, nil)
	t.Log("ten independent local type ID slot and sentinel expectations passed")
}
