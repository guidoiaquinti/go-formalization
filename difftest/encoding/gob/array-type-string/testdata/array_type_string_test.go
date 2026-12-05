package gob

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type gobArrayDisplayCycle [2]*gobArrayDisplayCycle

func TestGoLeanArrayTypeString(t *testing.T) {
	var rows strings.Builder
	arrayDescriptor := func(rt reflect.Type) *arrayType {
		t.Helper()
		info, err := getTypeInfo(userType(rt))
		if err != nil {
			t.Fatalf("type information for %v: %v", rt, err)
		}
		desc, ok := info.id.gobType().(*arrayType)
		if !ok {
			t.Fatalf("registered descriptor for %v is %T, want *arrayType", rt, info.id.gobType())
		}
		return desc
	}
	record := func(profile string, desc *arrayType, want string) {
		t.Helper()
		got := desc.string()
		if got != want || desc.string() != want {
			t.Fatalf("profile %q: display %q, want %q on both calls", profile, got, want)
		}
		fmt.Fprintf(&rows, "%s|%s\n", profile, got)
	}

	lengths := []int{0, 1, 2, 7, 9, 10, 99, 100, 255, 256}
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
	} {
		check := func(lengths ...int) {
			rt := fixture.typ
			for i := len(lengths) - 1; i >= 0; i-- {
				rt = reflect.ArrayOf(lengths[i], rt)
			}
			var row, expected strings.Builder
			fmt.Fprintf(&row, "0 %d", leaf)
			for _, length := range lengths {
				fmt.Fprint(&row, " ", length)
				expected.WriteString("[" + strconv.Itoa(length) + "]")
			}
			expected.WriteString(fixture.name)
			record(row.String(), arrayDescriptor(rt), expected.String())
		}
		for _, outer := range lengths {
			check(outer)
			for _, inner := range lengths {
				check(outer, inner)
			}
		}
		check(2, 100, 7)
	}

	cycle := reflect.TypeFor[gobArrayDisplayCycle]()
	record("1", arrayDescriptor(cycle), "[2]gobArrayDisplayCycle")
	for _, length := range []int{0, 1, 3, 10} {
		record(fmt.Sprintf("2 %d", length), arrayDescriptor(reflect.ArrayOf(length, cycle)),
			"["+strconv.Itoa(length)+"][2]gobArrayDisplayCycle")
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_ARRAY_DISPLAY"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
