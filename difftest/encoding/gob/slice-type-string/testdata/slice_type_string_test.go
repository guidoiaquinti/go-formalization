package gob

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

type gobSliceDisplayCycle []gobSliceDisplayCycle
type gobSliceDisplayFirst []gobSliceDisplaySecond
type gobSliceDisplaySecond []gobSliceDisplayFirst

func TestGoLeanSliceTypeString(t *testing.T) {
	var rows strings.Builder
	record := func(profile string, typ reflect.Type, want string) {
		t.Helper()
		info, err := getTypeInfo(userType(typ))
		if err != nil {
			t.Fatalf("type information for %v: %v", typ, err)
		}
		desc, ok := info.id.gobType().(*sliceType)
		if !ok {
			t.Fatalf("descriptor for %v is %T, want *sliceType", typ, info.id.gobType())
		}
		got := desc.string()
		if got != want || desc.string() != want {
			t.Fatalf("profile %q: display %q, want %q on both calls", profile, got, want)
		}
		fmt.Fprintf(&rows, "%s|%s\n", profile, got)
	}
	for leaf, fixture := range []struct {
		typ  reflect.Type
		name string
	}{
		{reflect.TypeFor[bool](), "bool"},
		{reflect.TypeFor[int16](), "int"},
		{reflect.TypeFor[uint32](), "uint"},
		{reflect.TypeFor[float32](), "float"},
		{reflect.TypeFor[complex64](), "complex"},
		{reflect.TypeFor[string](), "string"},
		{reflect.TypeFor[[]byte](), "bytes"},
		{reflect.TypeFor[[2]string](), "[2]string"},
	} {
		typ := fixture.typ
		for depth := 1; depth <= 8; depth++ {
			typ = reflect.SliceOf(typ)
			record(fmt.Sprintf("0 %d %d", leaf, depth), typ, strings.Repeat("[]", depth)+fixture.name)
		}
	}
	self := reflect.TypeFor[gobSliceDisplayCycle]()
	record("1", self, "[]gobSliceDisplayCycle")
	record("2", reflect.SliceOf(self), "[][]gobSliceDisplayCycle")
	mutual := reflect.TypeFor[gobSliceDisplayFirst]()
	record("3", mutual, "[][]gobSliceDisplayFirst")
	record("4", reflect.SliceOf(mutual), "[][][]gobSliceDisplayFirst")
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_SLICE_DISPLAY"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
