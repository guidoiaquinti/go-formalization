package reflect_test

import (
	"reflect"
	"slices"
	"testing"
	"unsafe"
)

type structFieldReviewEmbedded int
type structFieldReviewStatic struct {
	Pad byte
	*structFieldReviewEmbedded
	Étage string
}

func TestGoLeanReviewStructField(t *testing.T) {
	const owner = "example.invalid/fixture"
	const hiddenTag = "arbitrary tag bytes\t"
	dynamic := reflect.StructOf([]reflect.StructField{
		{Name: "Public", Type: reflect.TypeFor[int]()},
		{Name: "hidden", Type: reflect.TypeFor[int](), PkgPath: owner, Tag: hiddenTag},
	})
	var source structFieldReviewStatic
	static := reflect.TypeFor[structFieldReviewStatic]()
	cases := []struct {
		typ   reflect.Type
		index int
		want  reflect.StructField
	}{
		{dynamic, 0, reflect.StructField{Name: "Public", Type: reflect.TypeFor[int]()}},
		{dynamic, 1, reflect.StructField{Name: "hidden", Type: reflect.TypeFor[int](), PkgPath: owner,
			Tag: hiddenTag, Offset: unsafe.Sizeof(int(0))}},
		{static, 1, reflect.StructField{Name: "structFieldReviewEmbedded", Type: reflect.TypeFor[*structFieldReviewEmbedded](),
			Anonymous: true, PkgPath: "reflect_test", Offset: unsafe.Offsetof(source.structFieldReviewEmbedded)}},
		{static, 2, reflect.StructField{Name: "Étage", Type: reflect.TypeFor[string](), Offset: unsafe.Offsetof(source.Étage)}},
	}
	var dropTag, dropOwner, staticIndex int
	for _, c := range cases {
		got := reflect.GoLeanStructField(c.typ, c.index)
		w := c.want
		if got.Name != w.Name || got.Type != w.Type || got.Tag != w.Tag || got.Offset != w.Offset ||
			got.PkgPath != w.PkgPath || got.Anonymous != w.Anonymous || !slices.Equal(got.Index, []int{c.index}) {
			t.Fatalf("field %d: %+v, want %+v and singleton index", c.index, got, w)
		}
		if w.Tag != "" {
			dropTag++
		}
		if w.PkgPath != "" {
			dropOwner++
		}
		if c.index != 0 {
			staticIndex++
		}
	}
	for _, i := range []int{-1, 2} {
		func() {
			defer func() {
				if raised := recover(); raised != "reflect: Field index out of bounds" {
					t.Fatalf("bounds %d: %v", i, raised)
				}
			}()
			reflect.GoLeanStructField(dynamic, i)
		}()
	}
	if dropTag != 1 || dropOwner != 2 || staticIndex != 3 {
		t.Fatalf("unexpected mutation disagreements: tag=%d owner=%d index=%d", dropTag, dropOwner, staticIndex)
	}
	t.Logf("6 cases passed; dropped tag rejected on %d, dropped owner on %d, zero index on %d", dropTag, dropOwner, staticIndex)
}
