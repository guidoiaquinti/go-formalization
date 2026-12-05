package reflect_test

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"
)

type numOutWord int
type numOutNamed func(int, ...byte) (string, bool)
type numOutGeneric[T any] func(T, ...T) (T, bool)
type numOutReceiver struct{}

func (numOutReceiver) Fixed(_ []byte) int                      { return 0 }
func (numOutReceiver) Variadic(_ int, _ ...string) (int, bool) { return 0, false }

func numOutOutcome(t reflect.Type) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			out = "!" + fmt.Sprint(caught)
		}
	}()
	return strconv.Itoa(t.NumOut())
}

func TestGoLeanRtypeNumOut(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_REFLECT_TYPE_NUM_OUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	emit := func(typ reflect.Type, results int, variadic bool) {
		t.Helper()
		want := strconv.Itoa(results)
		if got := numOutOutcome(typ); got != want {
			t.Fatalf("%v: NumOut=%q, want %q", typ, got, want)
		}
		raw := reflect.GoLeanPackedNumOut(typ)
		packed := uint16(results)
		if variadic {
			packed |= 1 << 15
		}
		if raw != packed {
			t.Fatalf("%v: raw output count %#x, want %#x", typ, raw, packed)
		}
		fmt.Fprintf(rows, "1 %d|%s\n", raw, want)
	}
	for _, witness := range []struct {
		typ      reflect.Type
		results  int
		variadic bool
	}{
		{reflect.TypeFor[func()](), 0, false},
		{reflect.TypeFor[func(...int)](), 0, true},
		{reflect.TypeFor[func([]int) int](), 1, false},
		{reflect.TypeFor[func(...int) int](), 1, true},
		{reflect.TypeFor[func(int) (int, string, bool)](), 3, false},
		{reflect.TypeFor[numOutNamed](), 2, true},
		{reflect.TypeFor[numOutGeneric[numOutWord]](), 2, true},
		{reflect.TypeOf(numOutReceiver{}.Fixed), 1, false},
		{reflect.TypeOf(numOutReceiver.Fixed), 1, false},
		{reflect.TypeOf(numOutReceiver{}.Variadic), 2, true},
		{reflect.TypeOf(numOutReceiver.Variadic), 2, true},
	} {
		emit(witness.typ, witness.results, witness.variadic)
	}

	var counts []int
	for n := range 17 {
		counts = append(counts, n)
	}
	counts = append(counts, 31, 32, 63, 64, 111, 112, 127, 128)
	elements := []reflect.Type{reflect.TypeFor[int](), reflect.TypeFor[numOutWord](), reflect.TypeFor[string]()}
	for _, count := range counts {
		outputs := make([]reflect.Type, count)
		for i := range outputs {
			outputs[i] = elements[i%len(elements)]
		}
		for _, inputCount := range []int{0, 1, 2, 7, 16} {
			if count+inputCount > 128 {
				continue
			}
			args := make([]reflect.Type, inputCount)
			for i := range args {
				args[i] = elements[i%len(elements)]
			}
			if inputCount > 0 {
				args[inputCount-1] = reflect.TypeFor[[]numOutWord]()
			}
			emit(reflect.FuncOf(args, outputs, false), count, false)
			if inputCount > 0 {
				emit(reflect.FuncOf(args, outputs, true), count, true)
			}
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[int](), reflect.TypeFor[float64](),
		reflect.TypeFor[numOutWord](), reflect.TypeFor[string](), reflect.TypeFor[numOutReceiver](),
		reflect.TypeFor[*numOutNamed](), reflect.TypeFor[[1]numOutNamed](),
		reflect.TypeFor[[]numOutNamed](), reflect.TypeFor[map[int]numOutNamed](),
		reflect.TypeFor[chan numOutNamed](), reflect.TypeFor[any](),
		reflect.TypeFor[interface{ Probe(...int) int }](),
	} {
		want, got := "!reflect: NumOut of non-func type "+typ.String(), numOutOutcome(typ)
		if got != want {
			t.Fatalf("NumOut(%v) = %q, want %q", typ, got, want)
		}
		fmt.Fprint(rows, "0")
		for _, point := range typ.String() {
			fmt.Fprintf(rows, " %d", point)
		}
		fmt.Fprintf(rows, "|%s\n", got)
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
