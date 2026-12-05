package main

import (
	"fmt"
	"log"
	"reflect"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type capBool bool
type capInt int32
type capUint uint16
type capByte byte
type capBytes []byte
type capHidden[T any] struct{ value T }

type profile struct {
	kind, element int
	value         func(variant, route int) reflect.Value
}

func makeProfile[T any](kind, element int, makeValue func(int) T) profile {
	return profile{kind, element, func(variant, route int) reflect.Value {
		v := makeValue(variant)
		switch route {
		case 0:
			return reflect.ValueOf(v)
		case 1:
			return reflect.ValueOf(&v).Elem()
		default:
			return reflect.ValueOf(&capHidden[T]{v}).Elem().Field(0)
		}
	}}
}

func zeroProfile[T any](kind int) profile {
	return makeProfile(kind, 0, func(int) T { var z T; return z })
}

func plainBytes(variant int) []byte {
	if variant == 0 {
		return nil
	}
	n := [5]int{0, 0, 1, 3, 5}[variant]
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(1 + variant + i)
	}
	return b
}

func profiles() []profile {
	return []profile{
		{0, 0, func(int, int) reflect.Value { return reflect.Value{} }},
		makeProfile(1, 0, func(v int) bool { return v%2 == 1 }),
		makeProfile(1, 0, func(v int) capBool { return v%2 == 1 }),
		zeroProfile[int](2), zeroProfile[int8](3), zeroProfile[int16](4), zeroProfile[capInt](5), zeroProfile[int64](6),
		zeroProfile[uint](7), zeroProfile[byte](8), zeroProfile[capUint](9), zeroProfile[uint32](10), zeroProfile[uint64](11),
		zeroProfile[uintptr](12), zeroProfile[float64](14), zeroProfile[complex128](16), zeroProfile[string](24),
		makeProfile(23, 1, plainBytes),
		makeProfile(23, 1, func(v int) capBytes { return capBytes(plainBytes(v)) }),
		makeProfile(23, 2, func(v int) []capByte {
			in := plainBytes(v)
			if in == nil {
				return nil
			}
			out := make([]capByte, len(in))
			for i, b := range in {
				out[i] = capByte(b)
			}
			return out
		}),
		makeProfile(23, 3, func(v int) []int { return make([]int, len(plainBytes(v))) }),
		makeProfile(17, 1, func(v int) [3]byte { return [3]byte{byte(v + 1), byte(v + 2), byte(v + 3)} }),
		makeProfile(17, 2, func(v int) [3]capByte { return [3]capByte{capByte(v + 1), capByte(v + 2), capByte(v + 3)} }),
		makeProfile(17, 3, func(int) [3]int { return [3]int{} }),
	}
}

func capture(method string, v reflect.Value, run func() string) (result string) {
	defer func() {
		switch x := recover().(type) {
		case nil:
		case *reflect.ValueError:
			if x.Kind != v.Kind() {
				panic(fmt.Sprintf("incorrect panic kind: %v", x))
			}
			if method == "CanConvert" && x.Method == "reflect.Value.Type" {
				result = "!type-error"
			} else if x.Method == "reflect.Value."+method {
				result = fmt.Sprintf("!value-error%d", x.Kind)
			} else {
				panic(x)
			}
		case runtime.Error:
			if method != "CanConvert" || !strings.Contains(x.Error(), "nil pointer dereference") {
				panic(x)
			}
			result = "!nil-target"
		case string:
			panicNames := map[string]string{
				"reflect.Value.Addr of unaddressable value":       "!unaddressable",
				"reflect.Value.Bytes of non-byte slice":           "!non-byte-slice",
				"reflect.Value.Bytes of non-byte array":           "!non-byte-array",
				"reflect.Value.Bytes of unaddressable byte array": "!unaddressable-array",
			}
			code, ok := panicNames[x]
			if !ok {
				panic(x)
			}
			result = code
		default:
			panic(x)
		}
	}()
	return run()
}

func convertTarget(v reflect.Value, selector, extent int) reflect.Type {
	switch selector {
	case 0:
		return nil
	case 1:
		if !v.IsValid() {
			return nil
		}
		return v.Type()
	case 2:
		return reflect.TypeFor[int32]()
	case 3:
		return reflect.TypeFor[string]()
	case 4:
		return reflect.TypeFor[[]byte]()
	case 5:
		return reflect.TypeFor[any]()
	default:
		elem := [3]reflect.Type{reflect.TypeFor[byte](), reflect.TypeFor[capByte](), reflect.TypeFor[int]()}[(selector-6)/2]
		a := reflect.ArrayOf(extent, elem)
		if selector%2 != 0 {
			return reflect.PointerTo(a)
		}
		return a
	}
}

func observe(v reflect.Value, target reflect.Type) string {
	interfaceable := capture("CanInterface", v, func() string { return strconv.FormatBool(v.CanInterface()) })
	convertible := capture("CanConvert", v, func() string { return strconv.FormatBool(v.CanConvert(target)) })
	addr := capture("Addr", v, func() string {
		p := v.Addr()
		e := p.Elem()
		if p.Kind() != reflect.Pointer || e != v {
			panic("Addr lost the original referent or flags")
		}
		if e.Kind() == reflect.Bool && e.CanSet() {
			old := v.Bool()
			e.SetBool(!old)
			if v.Bool() == old {
				panic("Addr returned copied storage")
			}
			e.SetBool(old)
		}
		return strconv.FormatBool(!e.CanInterface())
	})
	b := capture("Bool", v, func() string { return strconv.FormatBool(v.Bool()) })
	byteText := capture("Bytes", v, func() string {
		got := v.Bytes()
		out := make([]string, len(got))
		for i, byteValue := range got {
			out[i] = strconv.Itoa(int(byteValue))
		}
		if len(got) > 0 {
			old := got[0]
			got[0] ^= 0xff
			if uint64(got[0]) != v.Index(0).Uint() {
				panic("Bytes returned copied storage")
			}
			got[0] = old
		}
		return fmt.Sprintf("%t:%s", got == nil, strings.Join(out, "."))
	})
	return fmt.Sprintf("%t|%t|%t|%s|%s|%s|%s|%s", v.CanSet(), v.CanUint(), v.CanInt(), interfaceable, convertible, addr, b, byteText)
}

func run() error {
	var input strings.Builder
	var rows, wants []string
	for _, p := range profiles() {
		for route := range 3 {
			for variant := range 5 {
				v := p.value(variant, route)
				if int(v.Kind()) != p.kind {
					return fmt.Errorf("wrong source fixture kind: %d", p.kind)
				}
				for target := range 12 {
					for extent := range 5 {
						row := fmt.Sprintf("%d %d %d %d %d %d", p.kind, p.element, route, variant, target, extent)
						rows = append(rows, row)
						input.WriteString(row + "\n")
						wants = append(wants, observe(v, convertTarget(v, target, extent)))
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-value-capabilities", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("profile %s: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive finite reflection value profiles agreed in Go and Lean\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
