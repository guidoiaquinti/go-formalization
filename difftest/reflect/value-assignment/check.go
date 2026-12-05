package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"unsafe"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type assignedInt int
type assignedText string
type assignedBytes []byte
type assignedByte byte
type hiddenAssignment[T any] struct{ value T }

var oldObject, newObject = 11, 22

type assignmentFixture struct {
	value   reflect.Value
	current func() reflect.Value
}

func assignmentWrap[T any](value T, route int) assignmentFixture {
	switch route {
	case 0:
		return assignmentFixture{reflect.ValueOf(value), func() reflect.Value { return reflect.ValueOf(&value).Elem() }}
	case 1:
		return assignmentFixture{reflect.ValueOf(&value).Elem(), func() reflect.Value { return reflect.ValueOf(&value).Elem() }}
	default:
		h := &hiddenAssignment[T]{value}
		return assignmentFixture{reflect.ValueOf(h).Elem().Field(0), func() reflect.Value { return reflect.ValueOf(&h.value).Elem() }}
	}
}

func assignmentValue(shape, route int, source bool) assignmentFixture {
	p := &oldObject
	item := byte(4)
	if source {
		p = &newObject
		item = 8
	}
	switch shape {
	case 0:
		return assignmentFixture{reflect.Value{}, func() reflect.Value { return reflect.Value{} }}
	case 1:
		return assignmentWrap(source, route)
	case 2:
		var n assignedInt = 3
		if source {
			n = -17
		}
		return assignmentWrap(n, route)
	case 3:
		if source {
			return assignmentWrap(assignedText("x"), route)
		}
		return assignmentWrap(assignedText("old"), route)
	case 4:
		return assignmentWrap([]byte{item}, route)
	case 5:
		return assignmentWrap(assignedBytes{item}, route)
	case 6:
		return assignmentWrap([]assignedByte{assignedByte(item)}, route)
	case 7:
		return assignmentWrap([]int{int(item)}, route)
	case 8:
		return assignmentWrap(unsafe.Pointer(p), route)
	case 9:
		var x any = "old"
		if source {
			x = 42
		}
		if route == 0 {
			s := struct{ V any }{x}
			return assignmentFixture{reflect.ValueOf(s).Field(0), func() reflect.Value { return reflect.ValueOf(s).Field(0) }}
		}
		return assignmentWrap(x, route)
	default:
		return assignmentWrap(p, route)
	}
}

func integerWire[T ~byte | ~int](xs []T) string {
	s := make([]string, len(xs))
	for i, x := range xs {
		s[i] = strconv.Itoa(int(x))
	}
	return strings.Join(s, ".")
}

func assignmentSummary(v reflect.Value) string {
	switch v.Kind() {
	case reflect.Invalid:
		return "-"
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	case reflect.Int:
		kind := "int"
		if v.Type() == reflect.TypeFor[assignedInt]() {
			kind = "named"
		}
		return fmt.Sprintf("%s:%d", kind, v.Int())
	case reflect.String:
		return "str:" + integerWire([]byte(v.String()))
	case reflect.Slice:
		parts := make([]int, v.Len())
		for i := range parts {
			x := v.Index(i)
			if x.Kind() == reflect.Uint8 {
				parts[i] = int(x.Uint())
			} else {
				parts[i] = int(x.Int())
			}
		}
		return fmt.Sprintf("slice:%t:%s", v.IsNil(), integerWire(parts))
	case reflect.UnsafePointer, reflect.Pointer:
		id := 0
		switch v.Pointer() {
		case 0:
		case uintptr(unsafe.Pointer(&oldObject)):
			id = 1
		case uintptr(unsafe.Pointer(&newObject)):
			id = 2
		default:
			panic("unrecognized pointer identity")
		}
		return fmt.Sprintf("ptr:%d", id)
	case reflect.Interface:
		if v.IsNil() {
			return "iface:nil"
		}
		return assignmentSummary(v.Elem())
	default:
		panic("unexpected assignment fixture kind")
	}
}

func assignmentCapture(method string, fn func() string) (result string) {
	defer func() {
		switch x := recover().(type) {
		case nil:
		case *reflect.ValueError:
			want := "reflect.Value." + method
			if method == "Swapper" {
				want = "Swapper"
			}
			if x.Method != want {
				panic(x)
			}
			result = fmt.Sprintf("!kind%d", x.Kind)
		case runtime.Error:
			if method != "Swapper" || !strings.HasPrefix(x.Error(), "runtime error: index out of range") {
				panic(x)
			}
			result = "!bounds"
		case string:
			start := "reflect: reflect.Value." + method + " using "
			switch {
			case x == start+"value obtained using unexported field":
				result = "!readonly"
			case x == start+"unaddressable value":
				result = "!unaddressable"
			case x == "reflect.Value.SetBytes of non-byte slice":
				result = "!non-byte-slice"
			case method == "Set" && strings.HasPrefix(x, "reflect.Set: value of type ") && strings.Contains(x, " is not assignable to type "):
				result = "!type"
			case method == "Swapper" && x == "reflect: slice index out of range":
				result = "!bounds"
			default:
				panic(x)
			}
		default:
			panic(x)
		}
	}()
	return fn()
}

func assignmentInputs(variant int) ([]byte, string, unsafe.Pointer) {
	var b []byte
	var s string
	var p unsafe.Pointer
	if variant >= 1 {
		b = []byte{}
		s = "\x00"
		p = unsafe.Pointer(&newObject)
	}
	if variant >= 2 {
		b = []byte{9, 11}
		s = "\x00\xc3\xa9\xff"
	}
	return b, s, p
}

func checkAssignmentAlias(src, dst reflect.Value) {
	if dst.Kind() == reflect.Interface {
		dst = dst.Elem()
	}
	if src.Kind() == reflect.Interface {
		src = src.Elem()
	}
	if !src.IsValid() || src.Kind() != reflect.Slice || dst.Kind() != reflect.Slice || src.Len() == 0 {
		return
	}
	x, y := src.Index(0), dst.Index(0)
	if x.Kind() == reflect.Uint8 {
		n := x.Uint()
		x.SetUint(n ^ 0xff)
		if y.Uint() != n^0xff {
			panic("byte assignment copied backing")
		}
		x.SetUint(n)
	} else if x.Kind() == reflect.Int {
		n := x.Int()
		x.SetInt(n + 1)
		if y.Int() != n+1 {
			panic("slice assignment copied backing")
		}
		x.SetInt(n)
	}
}

func observeAssignment(shape, route, source, variant int) string {
	apply := func(method string, fn func(assignmentFixture)) string {
		f := assignmentValue(shape, route, false)
		before := assignmentSummary(f.current())
		got := assignmentCapture(method, func() string { fn(f); return assignmentSummary(f.current()) })
		if strings.HasPrefix(got, "!") && assignmentSummary(f.current()) != before {
			panic("failed assignment changed destination")
		}
		return got
	}
	b, s, p := assignmentInputs(variant)
	general := apply("Set", func(f assignmentFixture) {
		var src reflect.Value
		switch source {
		case 0:
		case 1, 3:
			x := assignmentValue(shape, 1, true)
			src = x.value
			if source == 3 {
				src = assignmentValue(shape, 2, true).value
			}
		case 2:
			if f.value.IsValid() {
				src = reflect.Zero(f.value.Type())
			}
		case 4:
			src = reflect.ValueOf(s)
		case 5:
			src = reflect.ValueOf(b)
		case 6:
			src = reflect.ValueOf(p)
		default:
			src = reflect.ValueOf(42)
		}
		f.value.Set(src)
		checkAssignmentAlias(src, f.current())
	})
	return strings.Join([]string{
		general,
		apply("SetBytes", func(f assignmentFixture) {
			f.value.SetBytes(b)
			checkAssignmentAlias(reflect.ValueOf(b), f.current())
		}),
		apply("SetPointer", func(f assignmentFixture) { f.value.SetPointer(p) }),
		apply("SetString", func(f assignmentFixture) { f.value.SetString(s) }),
	}, "|")
}

type swapStruct struct {
	Key  *int
	Code int
}

func runSwap[T any](size, i, j int, value func(int) T, decode func(T) int) string {
	backing := make([]T, size+2)
	for x := range backing {
		backing[x] = value(x + 1)
	}
	swap := reflect.Swapper(backing[:size])
	state := assignmentCapture("Swapper", func() string { swap(i, j); return "ok" })
	out := make([]int, len(backing))
	for x, v := range backing {
		out[x] = decode(v)
	}
	return fmt.Sprintf("%t:%s", state == "ok", integerWire(out))
}

func observeSwap(shape, size, i, j int) string {
	switch shape {
	case 0, 1:
		return assignmentCapture("Swapper", func() string {
			if shape == 0 {
				reflect.Swapper(nil)
			} else {
				reflect.Swapper([2]byte{})
			}
			return "unexpected"
		})
	case 2:
		r := assignmentCapture("Swapper", func() string { reflect.Swapper([]byte(nil))(i, j); return "ok" })
		return fmt.Sprintf("%t:", r == "ok")
	case 3:
		return runSwap(size, i, j, func(n int) byte { return byte(n) }, func(n byte) int { return int(n) })
	case 4:
		return runSwap(size, i, j, func(n int) uint16 { return uint16(n) }, func(n uint16) int { return int(n) })
	case 5:
		return runSwap(size, i, j, func(n int) uint32 { return uint32(n) }, func(n uint32) int { return int(n) })
	case 6:
		return runSwap(size, i, j, func(n int) uint64 { return uint64(n) }, func(n uint64) int { return int(n) })
	case 7:
		return runSwap(size, i, j, func(n int) *int { return &n }, func(n *int) int { return *n })
	case 8:
		return runSwap(size, i, j, strconv.Itoa, func(s string) int {
			n, e := strconv.Atoi(s)
			if e != nil {
				panic(e)
			}
			return n
		})
	case 9:
		return runSwap(size, i, j, func(n int) swapStruct { return swapStruct{&n, n + 2} }, func(n swapStruct) int {
			if n.Code != *n.Key+2 {
				panic("partial struct swap")
			}
			return *n.Key
		})
	default:
		return runSwap(size, i, j, func(int) struct{} { return struct{}{} }, func(struct{}) int { return 0 })
	}
}

func run() error {
	var input strings.Builder
	var rows, wants []string
	add := func(shape, route, source, variant, seq, length, i, j int) {
		if seq == 2 {
			length = 0
		}
		row := fmt.Sprintf("%d %d %d %d %d %d %d %d", shape, route, source, variant, seq, length, i, j)
		rows = append(rows, row)
		input.WriteString(row + "\n")
		wants = append(wants, observeAssignment(shape, route, source, variant)+"|"+observeSwap(seq, length, i, j))
	}
	for shape := range 11 {
		for route := range 3 {
			for source := range 8 {
				for variant := range 3 {
					for _, n := range []int{-1, 0, 1, 2, 4} {
						add(shape, route, source, variant, (shape+route+source+variant)%11, variant, n, variant-1)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			add(random.IntN(11), random.IntN(3), random.IntN(8), random.IntN(3), random.IntN(11),
				random.IntN(6), random.IntN(8)-1, random.IntN(8)-1)
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-value-assignment", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("profile %s: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic and seeded reflection assignment profiles agreed in Go and Lean\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
