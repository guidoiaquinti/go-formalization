package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type stringMetadataNamed struct{ Field int }
type stringMetadata名 struct{ Field int }
type stringMetadataGeneric[T any] struct{ Value T }

func TestGoLeanRtypeString(t *testing.T) {
	var rows strings.Builder
	fixtures := []struct {
		descriptor reflect.Type
		want       string
	}{
		{reflect.TypeFor[int](), "int"},
		{reflect.TypeFor[*int](), "*int"},
		{reflect.TypeFor[**int](), "**int"},
		{reflect.TypeFor[[]byte](), "[]uint8"},
		{reflect.TypeFor[*[]byte](), "*[]uint8"},
		{reflect.TypeFor[[7]string](), "[7]string"},
		{reflect.TypeFor[map[string]*int](), "map[string]*int"},
		{reflect.TypeFor[chan<- *int](), "chan<- *int"},
		{reflect.TypeFor[<-chan bool](), "<-chan bool"},
		{reflect.TypeFor[func(...uint16) bool](), "func(...uint16) bool"},
		{reflect.TypeFor[struct{}](), "struct {}"},
		{reflect.TypeFor[struct{ Value *int }](), "struct { Value *int }"},
		{reflect.TypeFor[interface{ String() string }](), "interface { String() string }"},
		{reflect.TypeFor[stringMetadataNamed](), "reflect_test.stringMetadataNamed"},
		{reflect.TypeFor[*stringMetadataNamed](), "*reflect_test.stringMetadataNamed"},
		{reflect.TypeFor[**stringMetadataNamed](), "**reflect_test.stringMetadataNamed"},
		{reflect.TypeFor[stringMetadata名](), "reflect_test.stringMetadata名"},
		{reflect.TypeFor[*stringMetadata名](), "*reflect_test.stringMetadata名"},
		{reflect.TypeFor[stringMetadataGeneric[*int]](), "reflect_test.stringMetadataGeneric[*int]"},
		{reflect.TypeFor[*stringMetadataGeneric[*int]](), "*reflect_test.stringMetadataGeneric[*int]"},
		{reflect.SliceOf(reflect.TypeFor[*stringMetadataNamed]()), "[]*reflect_test.stringMetadataNamed"},
		{reflect.ArrayOf(77, reflect.TypeFor[[]bool]()), "[77][]bool"},
		{reflect.MapOf(reflect.TypeFor[int](), reflect.TypeFor[*stringMetadataNamed]()), "map[int]*reflect_test.stringMetadataNamed"},
		{reflect.FuncOf([]reflect.Type{reflect.TypeFor[[]int]()}, []reflect.Type{reflect.TypeFor[string]()}, true), "func(...int) string"},
	}
	for _, tag := range []string{"", `json:"名"`, `probe:"[.]"`, strings.Repeat("x", 130) + "\xff"} {
		typ := reflect.StructOf([]reflect.StructField{{Name: "Ω", Type: reflect.TypeFor[int](), Tag: reflect.StructTag(tag)}})
		want := "struct { Ω int"
		if tag != "" {
			want += " " + strconv.Quote(tag)
		}
		want += " }"
		fixtures = append(fixtures, struct {
			descriptor reflect.Type
			want       string
		}{typ, want})
		fixtures = append(fixtures, struct {
			descriptor reflect.Type
			want       string
		}{reflect.PointerTo(typ), "*" + want})
	}
	seen := [2]bool{}
	for _, c := range fixtures {
		raw, extra, got := reflect.GoLeanRtypeString(c.descriptor)
		if got != c.want {
			t.Fatalf("%v: String = %q, want %q", c.descriptor, got, c.want)
		}
		flag := 0
		if extra {
			if !strings.HasPrefix(raw, "*") {
				t.Fatalf("%v: ExtraStar raw metadata %q lacks star", c.descriptor, raw)
			}
			flag = 1
		}
		seen[flag] = true
		fmt.Fprint(&rows, flag)
		for i := range len(raw) {
			fmt.Fprintf(&rows, " %d", raw[i])
		}
		fmt.Fprint(&rows, "|bytes:")
		for i := range len(got) {
			if i != 0 {
				fmt.Fprint(&rows, ",")
			}
			fmt.Fprint(&rows, got[i])
		}
		fmt.Fprintln(&rows)
	}
	if !seen[0] || !seen[1] {
		t.Fatal("missing both ExtraStar representations")
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_TYPE_STRING"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
