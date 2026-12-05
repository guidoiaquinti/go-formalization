package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

type directFieldEmbed struct{ Number int }

type directFieldWitness struct {
	Flag byte `json:"flag"`
	*directFieldEmbed
	hidden int32 `x:"[]" y:"µ"`
	Ω      string
}

type directFieldZero struct {
	A [0]int
	B [0]int
	C byte
	Z [0]byte
}

func TestGoLeanStructField(t *testing.T) {
	var rows strings.Builder
	var witness directFieldWitness
	var zero directFieldZero
	static := []reflect.StructField{
		{Name: "Flag", Type: reflect.TypeFor[byte](), Tag: `json:"flag"`, Offset: unsafe.Offsetof(witness.Flag)},
		{Name: "directFieldEmbed", Type: reflect.TypeFor[*directFieldEmbed](), Offset: unsafe.Offsetof(witness.directFieldEmbed), Anonymous: true, PkgPath: "reflect_test"},
		{Name: "hidden", Type: reflect.TypeFor[int32](), Tag: `x:"[]" y:"µ"`, Offset: unsafe.Offsetof(witness.hidden), PkgPath: "reflect_test"},
		{Name: "Ω", Type: reflect.TypeFor[string](), Offset: unsafe.Offsetof(witness.Ω)},
	}
	zeros := []reflect.StructField{
		{Name: "A", Type: reflect.TypeFor[[0]int](), Offset: unsafe.Offsetof(zero.A)},
		{Name: "B", Type: reflect.TypeFor[[0]int](), Offset: unsafe.Offsetof(zero.B)},
		{Name: "C", Type: reflect.TypeFor[byte](), Offset: unsafe.Offsetof(zero.C)},
		{Name: "Z", Type: reflect.TypeFor[[0]byte](), Offset: unsafe.Offsetof(zero.Z)},
	}
	dynamic := make([]reflect.StructField, 260)
	for i := range dynamic {
		dynamic[i] = reflect.StructField{Name: "F" + strconv.Itoa(i), Type: reflect.TypeFor[int](), Offset: uintptr(i) * unsafe.Sizeof(int(0))}
	}
	fixtures := []struct {
		descriptor reflect.Type
		fields     []reflect.StructField
		owner      string
		indices    []int
	}{
		{reflect.TypeFor[struct{}](), nil, "", nil},
		{reflect.TypeFor[directFieldWitness](), static, "reflect_test", []int{0, 1, 2, 3}},
		{reflect.TypeFor[directFieldZero](), zeros, "reflect_test", []int{0, 1, 2, 3}},
		{reflect.StructOf(dynamic), dynamic, "", []int{0, 1, 127, 254, 255, 256, 257, 259}},
	}
	for _, c := range fixtures {
		ids := map[any]int{}
		id := func(value any) int {
			if value == nil || value == "" || value == reflect.StructTag("") {
				return 0
			}
			if prior, ok := ids[value]; ok {
				return prior
			}
			next := len(ids) + 1
			ids[value] = next
			return next
		}
		for _, index := range append([]int{-1024, -1, len(c.fields), len(c.fields) + 1}, c.indices...) {
			fmt.Fprint(&rows, index)
			for _, raw := range c.fields {
				exported, embedded := 0, 0
				if raw.PkgPath == "" {
					exported = 1
				}
				if raw.Anonymous {
					embedded = 1
				}
				fmt.Fprintf(&rows, " %d %d %d %d %d %d %d", id(raw.Name), id(raw.Type), id(raw.Tag), raw.Offset, id(c.owner), exported, embedded)
			}
			var got reflect.StructField
			var raised any
			func() {
				defer func() { raised = recover() }()
				got = reflect.GoLeanStructField(c.descriptor, index)
			}()
			if index < 0 || index >= len(c.fields) {
				if raised != "reflect: Field index out of bounds" {
					t.Fatalf("%v field %d: panic = %v, want bounds panic", c.descriptor, index, raised)
				}
				fmt.Fprintln(&rows, "|!reflect: Field index out of bounds")
				continue
			}
			want := c.fields[index]
			if raised != nil || got.Name != want.Name || got.Type != want.Type || got.Tag != want.Tag ||
				got.Offset != want.Offset || got.PkgPath != want.PkgPath || got.Anonymous != want.Anonymous ||
				!slices.Equal(got.Index, []int{index}) {
				t.Fatalf("%v field %d: got %+v and %v, want %+v with singleton index", c.descriptor, index, got, raised, want)
			}
			fmt.Fprintf(&rows, "|%d:%d:%d:%d:%d:%d:%t\n", id(got.Name), id(got.Type), id(got.Tag), got.Offset, id(got.PkgPath), got.Index[0], got.Anonymous)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_STRUCT_FIELD"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
