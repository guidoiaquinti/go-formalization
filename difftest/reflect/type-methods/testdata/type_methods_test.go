package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type sequenceConcrete int

func (sequenceConcrete) Alpha()         {}
func (sequenceConcrete) Gamma(int) bool { return true }
func (*sequenceConcrete) Beta()         {}
func (sequenceConcrete) hidden()        {}

type sequencePromoted struct{ sequenceConcrete }
type sequenceHiding struct {
	sequenceConcrete
	Alpha int
}
type sequenceInterface interface {
	Alpha()
	hidden(int)
	Gamma(int) bool
}
type sequenceGeneric[T any] interface {
	Take(...T)
	take() T
}

func TestGoLeanRtypeMethods(t *testing.T) {
	var rows strings.Builder
	fixtures := []struct {
		descriptor reflect.Type
		names      []string
	}{
		{reflect.TypeFor[int](), nil},
		{reflect.TypeFor[any](), nil},
		{reflect.TypeFor[interface{ hidden() }](), []string{"hidden"}},
		{reflect.TypeFor[sequenceConcrete](), []string{"Alpha", "Gamma"}},
		{reflect.TypeFor[*sequenceConcrete](), []string{"Alpha", "Beta", "Gamma"}},
		{reflect.TypeFor[sequencePromoted](), []string{"Alpha", "Gamma"}},
		{reflect.TypeFor[*sequenceHiding](), []string{"Beta", "Gamma"}},
		{reflect.TypeFor[sequenceInterface](), []string{"Alpha", "Gamma", "hidden"}},
		{reflect.TypeFor[sequenceGeneric[uint16]](), []string{"Take", "take"}},
		{reflect.TypeFor[reflect.Type](), nil},
	}
	scripts := [][]bool{nil, {false}, {true}, {true, false}, {true, true, false}, {false, true, true}, {true, true, true, false}}
	invocations := [][][]bool{
		{{false}, {true, false}, nil},
		{nil, {false, true, true}, {true, false}, {false}, nil},
		{{true}, {true, true, false}, nil, {true, true, true, false}, nil, {false}, nil},
	}
	for _, first := range scripts {
		for _, second := range scripts {
			invocations = append(invocations, [][]bool{first, second})
		}
	}
	for _, c := range fixtures {
		all := make([]reflect.Method, c.descriptor.NumMethod())
		names := make([]string, len(all))
		for i := range all {
			all[i] = c.descriptor.Method(i)
			names[i] = all[i].Name
		}
		if c.descriptor != reflect.TypeFor[reflect.Type]() && !slices.Equal(names, c.names) {
			t.Fatalf("%v: method names = %v, want %v", c.descriptor, names, c.names)
		}
		for _, scriptList := range invocations {
			sequence := reflect.GoLeanRtypeMethods(c.descriptor)
			fmt.Fprint(&rows, len(scriptList))
			results := make([]string, len(scriptList))
			for traversal, script := range scriptList {
				fmt.Fprintf(&rows, " %d", len(script))
				for _, keep := range script {
					if keep {
						fmt.Fprint(&rows, " 1")
					} else {
						fmt.Fprint(&rows, " 0")
					}
				}
				wantCount := len(all)
				if stop := slices.Index(script, false); stop >= 0 {
					wantCount = min(wantCount, stop+1)
				}
				var visited []string
				sequence(func(method reflect.Method) bool {
					i := len(visited)
					if i >= wantCount {
						t.Fatalf("%v traversal %d yielded after stop", c.descriptor, traversal+1)
					}
					want := all[i]
					if method.Name != want.Name || method.PkgPath != want.PkgPath ||
						method.Type != want.Type || method.Index != i || method.Func.IsValid() != want.Func.IsValid() ||
						(method.Func.IsValid() && method.Func.Pointer() != want.Func.Pointer()) {
						t.Fatalf("%v traversal %d method %d: unexpected metadata %+v, want %+v", c.descriptor, traversal+1, i, method, want)
					}
					visited = append(visited, strconv.Itoa(method.Index+1))
					return i >= len(script) || script[i]
				})
				if len(visited) != wantCount {
					t.Fatalf("%v traversal %d yielded %d methods, want %d", c.descriptor, traversal+1, len(visited), wantCount)
				}
				results[traversal] = strings.Join(visited, ",")
			}
			for i := range all {
				fmt.Fprintf(&rows, " %d", i+1)
			}
			fmt.Fprintf(&rows, "|%s\n", "["+strings.Join(results, ";")+"]")
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_TYPE_METHODS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
