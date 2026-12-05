package reflect_test

import (
	"os"
	"reflect"
	"strconv"
	"testing"
)

type numMethodFixture int

func (numMethodFixture) Exported()       {}
func (numMethodFixture) hidden()         {}
func (*numMethodFixture) Pointer()       {}
func (*numMethodFixture) pointerHidden() {}

type numMethodEmbedded struct{ numMethodFixture }
type numMethodEmbeddedPointer struct{ *numMethodFixture }
type numMethodShadow struct {
	numMethodFixture
	Exported int
}

type numMethodHidden interface{ hidden() }
type numMethodMixed interface {
	numMethodHidden
	Exported()
}
type numMethodDuplicate interface {
	numMethodMixed
	hidden()
	Other()
}

func TestGoLeanRtypeNumMethod(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_REFLECT_TYPE_NUM_METHOD"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	fixtures := []struct {
		descriptor       reflect.Type
		exported, hidden int
	}{
		{reflect.TypeFor[int](), 0, 0},
		{reflect.TypeFor[*int](), 0, 0},
		{reflect.TypeFor[[]numMethodFixture](), 0, 0},
		{reflect.TypeFor[[2]numMethodFixture](), 0, 0},
		{reflect.TypeFor[map[int]numMethodFixture](), 0, 0},
		{reflect.TypeFor[chan numMethodFixture](), 0, 0},
		{reflect.TypeFor[func(numMethodFixture)](), 0, 0},
		{reflect.TypeFor[numMethodFixture](), 1, 1},
		{reflect.TypeFor[*numMethodFixture](), 2, 2},
		{reflect.TypeFor[**numMethodFixture](), 0, 0},
		{reflect.TypeFor[numMethodEmbedded](), 1, 1},
		{reflect.TypeFor[*numMethodEmbedded](), 2, 2},
		{reflect.TypeFor[numMethodEmbeddedPointer](), 2, 2},
		{reflect.TypeFor[numMethodShadow](), 0, 1},
		{reflect.TypeFor[*numMethodShadow](), 1, 2},
		{reflect.TypeFor[any](), 0, 0},
		{reflect.TypeFor[numMethodHidden](), 0, 1},
		{reflect.TypeFor[numMethodMixed](), 1, 1},
		{reflect.TypeFor[numMethodDuplicate](), 2, 1},
		{reflect.TypeFor[*numMethodMixed](), 0, 0},
	}
	for _, c := range fixtures {
		descriptor := c.descriptor
		iface := descriptor.Kind() == reflect.Interface
		want := c.exported
		if iface {
			want += c.hidden
		}
		methods := reflect.GoLeanRtypeNumMethod(descriptor)
		if methods != want {
			t.Fatalf("%v: NumMethod = %d, want %d", descriptor, methods, want)
		}
		for i := range methods {
			if got := descriptor.Method(i).IsExported(); !iface && !got {
				t.Fatalf("%v: concrete Method(%d) is unexported", descriptor, i)
			}
		}
		bit := 0
		if iface {
			bit = 1
		}
		if _, err := f.WriteString(strconv.Itoa(bit) + " " + strconv.Itoa(c.exported) + " " + strconv.Itoa(c.hidden) + "|" + strconv.Itoa(methods) + "\n"); err != nil {
			t.Fatal(err)
		}
	}
}
