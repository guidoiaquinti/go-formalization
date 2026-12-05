package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

type indexMethodValue int

func (v indexMethodValue) Alpha(delta int) int { return int(v) + delta }
func (v indexMethodValue) Spread(values ...int) int {
	total := int(v)
	for _, value := range values {
		total += value
	}
	return total
}
func (v *indexMethodValue) Pointer() int { return int(*v) }
func (indexMethodValue) hidden()         {}

type indexMethodPromoted struct{ indexMethodValue }
type indexMethodInterface interface {
	Alpha(int) int
	hidden(string)
}
type indexMethodGeneric[T any] interface{ Take(...T) T }

func TestGoLeanRtypeMethod(t *testing.T) {
	type methodWitness struct {
		name, path string
		signature  reflect.Type
	}
	fixtures := []struct {
		descriptor reflect.Type
		methods    []methodWitness
	}{
		{reflect.TypeFor[int](), nil},
		{reflect.TypeFor[any](), nil},
		{reflect.TypeFor[indexMethodValue](), []methodWitness{
			{"Alpha", "", reflect.TypeFor[func(indexMethodValue, int) int]()},
			{"Spread", "", reflect.TypeFor[func(indexMethodValue, ...int) int]()},
		}},
		{reflect.TypeFor[*indexMethodValue](), []methodWitness{
			{"Alpha", "", reflect.TypeFor[func(*indexMethodValue, int) int]()},
			{"Pointer", "", reflect.TypeFor[func(*indexMethodValue) int]()},
			{"Spread", "", reflect.TypeFor[func(*indexMethodValue, ...int) int]()},
		}},
		{reflect.TypeFor[indexMethodPromoted](), []methodWitness{
			{"Alpha", "", reflect.TypeFor[func(indexMethodPromoted, int) int]()},
			{"Spread", "", reflect.TypeFor[func(indexMethodPromoted, ...int) int]()},
		}},
		{reflect.TypeFor[indexMethodInterface](), []methodWitness{
			{"Alpha", "", reflect.TypeFor[func(int) int]()},
			{"hidden", "reflect_test", reflect.TypeFor[func(string)]()},
		}},
		{reflect.TypeFor[indexMethodGeneric[uint16]](), []methodWitness{
			{"Take", "", reflect.TypeFor[func(...uint16) uint16]()},
		}},
	}
	var rows strings.Builder
	for _, fixture := range fixtures {
		iface := fixture.descriptor.Kind() == reflect.Interface
		ids := map[any]int{}
		id := func(value any) int {
			if value == nil || value == "" {
				return 0
			}
			if prior, ok := ids[value]; ok {
				return prior
			}
			next := len(ids) + 1
			ids[value] = next
			return next
		}
		writeSignature := func(out *strings.Builder, signature reflect.Type, firstArg int) {
			flag := 0
			if signature.IsVariadic() {
				flag = 1
			}
			fmt.Fprintf(out, " %d %d %d", flag, signature.NumIn()-firstArg, signature.NumOut())
			for i := firstArg; i < signature.NumIn(); i++ {
				fmt.Fprintf(out, " %d", id(signature.In(i)))
			}
			for i := range signature.NumOut() {
				fmt.Fprintf(out, " %d", id(signature.Out(i)))
			}
		}
		count := len(fixture.methods)
		indices := []int{-1024, -1, count, count + 1}
		for i := range count {
			indices = append(indices, i)
		}
		for _, index := range indices {
			var got reflect.Method
			var raised any
			func() {
				defer func() { raised = recover() }()
				got = reflect.GoLeanRtypeMethod(fixture.descriptor, index)
			}()
			if iface {
				if index < 0 || index >= count {
					if raised != nil || got != (reflect.Method{}) {
						t.Fatalf("%v index %d: wanted zero method, got %+v and %v", fixture.descriptor, index, got, raised)
					}
					fmt.Fprintf(&rows, "0 0 %d|zero\n", index)
					continue
				}
				fmt.Fprintf(&rows, "0 1 %d %d %d", index, id(fixture.methods[index].name), id(fixture.methods[index].path))
				writeSignature(&rows, fixture.methods[index].signature, 0)
			} else {
				fmt.Fprintf(&rows, "1 %d %d", id(fixture.descriptor), index)
				for _, method := range fixture.methods {
					fmt.Fprintf(&rows, " %d", id(method.name))
					if method.signature.In(0) != fixture.descriptor {
						t.Fatal("bad fixture receiver")
					}
					writeSignature(&rows, method.signature, 1)
				}
				if index < 0 || index >= count {
					if raised != "reflect: Method index out of range" {
						t.Fatalf("%v index %d: wanted bounds panic, got %v", fixture.descriptor, index, raised)
					}
					fmt.Fprintln(&rows, "|bounds panic")
					continue
				}
			}
			want := fixture.methods[index]
			if raised != nil || got.Name != want.name || got.PkgPath != want.path || got.Type != want.signature ||
				got.Index != index || got.Func.IsValid() == iface {
				t.Fatalf("%v index %d: got %+v and %v, want %+v", fixture.descriptor, index, got, raised, want)
			}
			if !iface && got.Func.Type() != want.signature {
				t.Fatalf("%v index %d: Func.Type = %v, want %v", fixture.descriptor, index, got.Func.Type(), want.signature)
			}
			switch {
			case fixture.descriptor == reflect.TypeFor[indexMethodValue]() && got.Name == "Alpha":
				if got.Func.Pointer() != reflect.ValueOf(indexMethodValue.Alpha).Pointer() {
					t.Fatal("Alpha function entry differs from method expression")
				}
			case fixture.descriptor == reflect.TypeFor[indexMethodValue]() && got.Name == "Spread":
				result := got.Func.CallSlice([]reflect.Value{reflect.ValueOf(indexMethodValue(7)), reflect.ValueOf([]int{5, 6})})
				if result[0].Int() != 18 {
					t.Fatal("Spread called the wrong implementation")
				}
			case fixture.descriptor == reflect.TypeFor[*indexMethodValue]() && got.Name == "Pointer":
				receiver := indexMethodValue(11)
				result := got.Func.Call([]reflect.Value{reflect.ValueOf(&receiver)})
				if result[0].Int() != 11 {
					t.Fatal("Pointer called the wrong implementation")
				}
			}
			flag := 0
			if got.Func.IsValid() {
				flag = 1
			}
			var output strings.Builder
			fmt.Fprintf(&output, "%d %d %d %d", id(got.Name), id(got.PkgPath), got.Index, flag)
			writeSignature(&output, got.Type, 0)
			fmt.Fprintf(&rows, "|%s\n", output.String())
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_TYPE_METHOD"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
