package json

import (
	"reflect"
	"runtime"
	"runtime/debug"
	"sync"
	"testing"
)

func TestGoLeanStringPoolIndependent(t *testing.T) {
	old := stringsPools
	defer func() { stringsPools = old }()
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	reset := func() {
		stringsPools = &sync.Pool{New: func() any { return new(stringSlice) }}
	}
	reset()

	backing := stringSlice{"live", "dormant", "end"}
	holder := backing[:1]
	stringsPools.Put(&holder)
	got := getStrings(3)
	if got != &holder || len(*got) != 3 || cap(*got) != 3 || &(*got)[0] != &backing[0] ||
		!reflect.DeepEqual(*got, stringSlice{"live", "dormant", "end"}) {
		t.Fatalf("in-capacity get did not retain holder and dormant entries: %#v", got)
	}
	stringsPools.Put(got)
	grown := getStrings(5)
	if grown != &holder || len(*grown) != 5 || cap(*grown) != 5 || &(*grown)[0] == &backing[0] ||
		!reflect.DeepEqual(*grown, stringSlice{"", "", "", "", ""}) {
		t.Fatalf("growing get did not reuse holder with zeroed new backing: %#v", grown)
	}
	if !reflect.DeepEqual(backing, stringSlice{"live", "dormant", "end"}) {
		t.Fatal("growing get changed the old backing")
	}

	for _, capacity := range []int{1024, 1025} {
		reset()
		data := make(stringSlice, capacity)
		data[0], data[1], data[capacity-1] = "live", "dormant", "far"
		s := data[:1]
		putStrings(&s)
		if got := stringsPools.Get(); got != &s {
			t.Fatalf("capacity %d: wrong returned holder", capacity)
		}
		if capacity == 1024 {
			if len(s) != 1 || cap(s) != capacity || &s[0] != &data[0] ||
				data[0] != "" || data[1] != "dormant" || data[capacity-1] != "far" {
				t.Fatalf("capacity %d: retain did not clear only live prefix", capacity)
			}
		} else if s != nil || data[0] != "live" || data[1] != "dormant" || data[capacity-1] != "far" {
			t.Fatalf("capacity %d: discard modified aliased backing", capacity)
		}
	}

	reset()
	if cold := getStrings(0); cold == nil || *cold != nil {
		t.Fatalf("cold zero request should return a holder with a nil slice: %#v", cold)
	}
	empty := make(stringSlice, 0)
	putStrings(&empty)
	if warm := getStrings(0); warm != &empty || *warm == nil {
		t.Fatalf("warm zero request should retain a nonnil empty slice: %#v", warm)
	}
}
