package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type sampleByte uint8
type namedBytes []sampleByte
type otherBytes []sampleByte

type fixture struct {
	start, length, capacity, source, amount, mode int
	data                                          [8]sampleByte
}

func render(data []sampleByte) string {
	parts := make([]string, len(data))
	for i, b := range data {
		parts[i] = strconv.Itoa(int(b))
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func appendError(p any) int {
	if e, ok := p.(*reflect.ValueError); ok && e.Kind == reflect.Int {
		return 1
	}
	message := fmt.Sprint(p)
	switch {
	case strings.Contains(message, "not assignable"):
		return 2
	case strings.HasPrefix(message, "reflect.AppendSlice: "):
		return 3
	case strings.HasPrefix(message, "reflect.Copy: "):
		return 5
	default:
		panic(p)
	}
}

func runOp(f fixture, op int) (result string) {
	backing := f.data[:]
	dst := namedBytes(backing[f.start : f.start+f.length : f.start+f.capacity])
	src := otherBytes(backing[f.source : f.source+f.amount])
	dv, sv := reflect.ValueOf(dst), reflect.ValueOf(src)
	copied := 0
	var out reflect.Value
	if f.mode == 1 {
		dv = reflect.ValueOf(42)
	}
	if f.mode == 2 {
		sv = reflect.ValueOf(make([]byte, f.amount))
	}
	if f.mode == 3 && op != 0 {
		sv = reflect.ValueOf(42)
	}
	defer func() {
		if p := recover(); p != nil {
			code := appendError(p)
			if op == 2 && code == 1 {
				code = 4
			}
			result = fmt.Sprintf("%d:%s:[]:0:0", code, render(backing))
		}
	}()
	switch op {
	case 0:
		values := make([]reflect.Value, len(src))
		for i := range values {
			values[i] = reflect.ValueOf(src).Index(i)
		}
		if f.mode == 2 && len(values) > 0 {
			values[len(values)/2] = reflect.ValueOf(byte(7))
		}
		out = reflect.Append(dv, values...)
	case 1:
		out = reflect.AppendSlice(dv, sv)
	case 2:
		if f.mode == 4 {
			raw := make([]byte, len(src))
			for i, b := range src {
				raw[i] = byte(b)
			}
			sv = reflect.ValueOf(string(raw))
		}
		copied = reflect.Copy(dv, sv)
	}
	var output namedBytes
	shared := 0
	if out.IsValid() {
		output = out.Interface().(namedBytes)
		if out.Len() != f.length+f.amount || out.Cap() < out.Len() {
			panic("invalid result shape")
		}
		if out.Pointer() == reflect.ValueOf(dst).Pointer() {
			shared = 1
		}
	}
	return fmt.Sprintf("0:%s:%s:%d:%d", render(backing), render(output), shared, copied)
}

func run() error {
	values := [8]sampleByte{1, 2, 3, 4, 5, 6, 7, 8}
	var fixtures []fixture
	for start := range 3 {
		for length := range 4 {
			for source := range 5 {
				for mode := range 5 {
					fixtures = append(fixtures, fixture{start, length, min(8-start, length+source), source, 3, mode, values})
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			start, source := random.IntN(5), random.IntN(5)
			capacity := 1 + random.IntN(8-start)
			fixtures = append(fixtures, fixture{start, random.IntN(capacity + 1), capacity, source,
				1 + random.IntN(8-source), random.IntN(5), values})
		}
	}
	var input strings.Builder
	for _, f := range fixtures {
		fmt.Fprintf(&input, "%d %d %d %d %d %d", f.start, f.length, f.capacity, f.source, f.amount, f.mode)
		for _, x := range f.data {
			fmt.Fprintf(&input, " %d", x)
		}
		fmt.Fprintln(&input)
	}
	for i, got := range check.LeanRows("godiff-reflect-sequence-copy", len(fixtures), strings.NewReader(input.String())) {
		f := fixtures[i]
		want := strings.Join([]string{runOp(f, 0), runOp(f, 1), runOp(f, 2)}, " ")
		if got != want {
			return fmt.Errorf("fixture %+v: Lean %q, Go %q", f, got, want)
		}
	}
	overlap := namedBytes{1, 2, 3, 4, 5}
	count := reflect.Copy(reflect.ValueOf(overlap[1:]), reflect.ValueOf(overlap[:4]))
	array := [3]sampleByte{}
	copied := reflect.Copy(reflect.ValueOf(&array).Elem(), reflect.ValueOf("hi"))
	if count != 4 || !slices.Equal(overlap, namedBytes{1, 1, 2, 3, 4}) ||
		copied != 2 || array != [3]sampleByte{'h', 'i', 0} {
		return fmt.Errorf("overlapping or addressable array copy control failed")
	}
	fmt.Printf("%d deterministic reflection sequence fixtures matched across three declarations\n", len(fixtures))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
