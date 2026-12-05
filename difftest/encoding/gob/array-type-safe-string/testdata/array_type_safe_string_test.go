package gob

import (
	"fmt"
	"maps"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

type gobSafeArrayInner [2]int16
type gobSafeArrayOuter [3]gobSafeArrayInner
type gobSafeArrayCycle [2]*gobSafeArrayCycle
type gobSafeArrayCycleOuter [3]gobSafeArrayCycle
type gobSafeArrayAnonymousOuter [3][2]int16

func TestGoLeanArrayTypeSafeString(t *testing.T) {
	var rows strings.Builder
	arrayDescriptor := func(rt reflect.Type) *arrayType {
		t.Helper()
		info, err := getTypeInfo(userType(rt))
		if err != nil {
			t.Fatalf("type information for %v: %v", rt, err)
		}
		desc, ok := info.id.gobType().(*arrayType)
		if !ok {
			t.Fatalf("descriptor for %v is %T, want *arrayType", rt, info.id.gobType())
		}
		return desc
	}
	// Register the named children directly first so their descriptors
	// carry the declared names even when they are later reached as elements.
	arrayDescriptor(reflect.TypeFor[gobSafeArrayInner]())
	arrayDescriptor(reflect.TypeFor[gobSafeArrayCycle]())
	for kind, rt := range []reflect.Type{
		reflect.TypeFor[gobSafeArrayOuter](),
		reflect.TypeFor[gobSafeArrayCycleOuter](),
		reflect.TypeFor[gobSafeArrayAnonymousOuter](),
	} {
		outer := arrayDescriptor(rt)
		inner, ok := outer.Elem.gobType().(*arrayType)
		if !ok || inner.Id == outer.Id {
			t.Fatalf("unexpected nested array descriptor for %v", rt)
		}
		keys := [4]typeId{outer.Id, inner.Id, tInt, -1}
		render := func(seen map[typeId]bool) string {
			var out strings.Builder
			for _, key := range keys {
				switch value, present := seen[key]; {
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
			profile := code
			seen := make(map[typeId]bool)
			var arguments [4]int
			for index, key := range keys {
				arguments[index] = profile % 3
				profile /= 3
				switch arguments[index] {
				case 1:
					seen[key] = false
				case 2:
					seen[key] = true
				}
			}
			expected := maps.Clone(seen)
			want := outer.Name
			if !expected[outer.Id] {
				expected[outer.Id] = true
				want = "[3]" + inner.Name
				if !expected[inner.Id] {
					expected[inner.Id] = true
					suffix := "int"
					if kind == 1 {
						suffix = inner.Name
					}
					want = "[3][2]" + suffix
				}
			}
			got := outer.safeString(seen)
			if got != want || !maps.Equal(seen, expected) {
				t.Fatalf("kind %d map %v: got %q and %v, want %q and %v", kind, arguments, got, seen, want, expected)
			}
			after := render(seen)
			again := outer.safeString(seen)
			if again != outer.Name || !maps.Equal(seen, expected) {
				t.Fatalf("repeated call: got %q and %v, want %q and %v", again, seen, outer.Name, expected)
			}
			fmt.Fprintf(&rows, "%d %d %d %d %d|%s;%s;%s;%s\n", kind,
				arguments[0], arguments[1], arguments[2], arguments[3], got, after, again, render(seen))
		}
		func() {
			defer func() {
				if _, ok := recover().(runtime.Error); !ok {
					t.Fatalf("safeString on nil seen map for %v did not raise a runtime panic", rt)
				}
				fmt.Fprintf(&rows, "%d -1|panic\n", kind)
			}()
			outer.safeString(nil)
		}()
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_ARRAY_SAFE_DISPLAY"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
