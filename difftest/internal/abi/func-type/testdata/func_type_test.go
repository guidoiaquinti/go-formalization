package abi_test

import (
	"bufio"
	"fmt"
	"internal/abi"
	"math/rand/v2"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

type sampleABIPlain func(int, string) (bool, *int)
type sampleABIVariadic func(bool, ...string) int
type sampleABIEmpty func()

func (sampleABIPlain) marker()    {}
func (sampleABIVariadic) marker() {}
func (sampleABIEmpty) marker()    {}

func abiFuncPanic(f func() *abi.Type, ids map[*abi.Type]int) (text string) {
	defer func() {
		if failure := recover(); failure != nil {
			if _, ok := failure.(interface{ RuntimeError() }); ok && strings.Contains(fmt.Sprint(failure), "index out of range") {
				text = "panic"
			} else {
				panic(failure)
			}
		}
	}()
	return strconv.Itoa(ids[f()])
}

func TestGoLeanABIFuncType(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_ABI_FUNC_TYPE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	width := int(unsafe.Sizeof(uintptr(0)))
	fixed := []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[string](), reflect.TypeFor[bool](),
		reflect.TypeFor[*int](), reflect.TypeFor[[]string](), reflect.TypeFor[[]int](),
	}
	ids := make(map[*abi.Type]int, len(fixed))
	typeIDs := make(map[reflect.Type]int, len(fixed))
	for i, r := range fixed {
		ids[abi.TypeOf(reflect.Zero(r).Interface())] = i + 1
		typeIDs[r] = i + 1
	}
	listText := func(ids []int) string {
		parts := make([]string, len(ids))
		for i, v := range ids {
			parts[i] = strconv.Itoa(v)
		}
		return strings.Join(parts, ",")
	}
	describe := func(rt reflect.Type, input, output []reflect.Type, isVariadic, named bool) func(int, int) {
		t.Helper()
		ft := abi.TypeOf(reflect.Zero(rt).Interface()).FuncType()
		ni, no := len(input), len(output)
		variadic := 0
		if isVariadic {
			variadic = 1
		}
		uncommon := 0
		if named {
			uncommon = 1
		}
		in, out := make([]int, ni), make([]int, no)
		for i := range in {
			in[i] = typeIDs[input[i]]
		}
		for i := range out {
			out[i] = typeIDs[output[i]]
		}
		if ft.NumIn() != ni || ft.NumOut() != no || ft.IsVariadic() != isVariadic || (ft.TFlag&abi.TFlagUncommon != 0) != named {
			t.Fatal("function metadata header differs from the declared or synthesized signature")
		}
		actualSlice := func(got []*abi.Type) string {
			if got == nil {
				return "nil"
			}
			values := make([]int, len(got))
			for i, typ := range got {
				values[i] = ids[typ]
			}
			offset := uintptr(unsafe.Pointer(&got[0])) - uintptr(unsafe.Pointer(ft))
			return fmt.Sprintf("%d:%d:%d:%s", offset, len(got), cap(got), listText(values))
		}
		expectedSlice := func(values []int, start int) string {
			if len(values) == 0 {
				return "nil"
			}
			return fmt.Sprintf("%d:%d:%d:%s", start, len(values), len(values), listText(values))
		}
		base := int(unsafe.Sizeof(*ft)) + uncommon*int(unsafe.Sizeof(abi.UncommonType{}))
		actualIn, actualOut := actualSlice(ft.InSlice()), actualSlice(ft.OutSlice())
		if actualIn != expectedSlice(in, base) || actualOut != expectedSlice(out, base+ni*width) {
			t.Fatalf("slice identity, order, capacity or backing offset differs for %v", rt)
		}
		prefix := fmt.Sprintf("%d %d %d %d", width, uncommon, ni, no+variadic*32768)
		head := fmt.Sprintf("%d|%d|%d|%s|%s", ni, no, variadic, actualIn, actualOut)
		param := func(values []int, i int) string {
			if i < 0 || i >= len(values) {
				return "panic"
			}
			return strconv.Itoa(values[i])
		}
		return func(i, j int) {
			gotIn := abiFuncPanic(func() *abi.Type { return ft.In(i) }, ids)
			gotOut := abiFuncPanic(func() *abi.Type { return ft.Out(j) }, ids)
			if gotIn != param(in, i) || gotOut != param(out, j) {
				t.Fatalf("indexed metadata differed for %v at (%d,%d)", rt, i, j)
			}
			fmt.Fprintf(rows, "%s %d %d", prefix, i, j)
			for _, v := range in {
				fmt.Fprintf(rows, " %d", v)
			}
			for _, v := range out {
				fmt.Fprintf(rows, " %d", v)
			}
			fmt.Fprintf(rows, "|%s|%s|%s\n", head, gotIn, gotOut)
		}
	}
	for _, fixture := range []struct {
		typ             reflect.Type
		in, out         []reflect.Type
		variadic, named bool
	}{
		{reflect.TypeFor[func()](), nil, nil, false, false},
		{reflect.TypeFor[func(int)](), fixed[:1], nil, false, false},
		{reflect.TypeFor[func() string](), nil, fixed[1:2], false, false},
		{reflect.TypeFor[sampleABIPlain](), fixed[:2], fixed[2:4], false, true},
		{reflect.TypeFor[sampleABIVariadic](), []reflect.Type{fixed[2], fixed[4]}, fixed[:1], true, true},
		{reflect.TypeFor[sampleABIEmpty](), nil, nil, false, true},
	} {
		emit := describe(fixture.typ, fixture.in, fixture.out, fixture.variadic, fixture.named)
		for i := -1; i <= len(fixture.in); i++ {
			for j := -1; j <= len(fixture.out); j++ {
				emit(i, j)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		type signature struct {
			test    func(int, int)
			in, out int
		}
		signatures := make([]signature, 256)
		randomTypes := func(n int) []reflect.Type {
			ts := make([]reflect.Type, n)
			for i := range ts {
				ts[i] = fixed[rng.IntN(len(fixed))]
			}
			return ts
		}
		for i := range signatures {
			in, out := randomTypes(rng.IntN(10)), randomTypes(rng.IntN(10))
			variadic := len(in) > 0 && rng.IntN(2) == 0
			if variadic {
				in[len(in)-1] = fixed[4+rng.IntN(2)]
			}
			rt := reflect.FuncOf(in, out, variadic)
			signatures[i] = signature{describe(rt, in, out, variadic, false), len(in), len(out)}
		}
		for range 17000 {
			s := signatures[rng.IntN(len(signatures))]
			s.test(rng.IntN(s.in+2)-1, rng.IntN(s.out+2)-1)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
