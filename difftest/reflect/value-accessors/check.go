package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"reflect"
	"strconv"
	"strings"
	"unsafe"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type accessInt int16
type accessUint uint32
type accessFloat float32
type accessComplex complex64
type accessString string
type accessHidden[T any] struct{ value T }
type methodFixture struct{}

func (methodFixture) Call(int) string { return "" }

var sampleInt int

type valueProfile struct {
	kind, width int
	static      reflect.Type
	method      bool
	makeValue   func(a, b uint64, route int) reflect.Value
}

func profileFor[T any](kind, width int, newValue func(uint64, uint64) T) valueProfile {
	return valueProfile{kind: kind, width: width, static: reflect.ValueOf((*T)(nil)).Type().Elem(),
		makeValue: func(a, b uint64, route int) reflect.Value {
			value := newValue(a, b)
			switch route {
			case 0:
				return reflect.ValueOf(&value).Elem()
			case 1:
				return reflect.ValueOf(&accessHidden[T]{value}).Elem().Field(0)
			default:
				v := reflect.ValueOf(value)
				// ValueOf unwraps interfaces, so retain their static container.
				if kind == 20 {
					return reflect.ValueOf(&value).Elem()
				}
				return v
			}
		},
	}
}

func accessText(a, b uint64) string {
	bytes := make([]byte, 16)
	for i := range 8 {
		bytes[i] = byte(a >> (8 * i))
		bytes[i+8] = byte(b >> (8 * i))
	}
	return string(bytes[:int(b%17)])
}

func valueProfiles() []valueProfile {
	return []valueProfile{
		{makeValue: func(a, b uint64, route int) reflect.Value {
			switch route {
			case 0:
				return reflect.Value{}
			case 1:
				return reflect.ValueOf(nil)
			default:
				return reflect.ValueOf((*int)(nil)).Elem()
			}
		}},
		profileFor(1, 1, func(a, b uint64) bool { return a%2 == 1 }),
		profileFor(2, strconv.IntSize, func(a, b uint64) int { return int(a) }),
		profileFor(3, 8, func(a, b uint64) int8 { return int8(a) }),
		profileFor(4, 16, func(a, b uint64) accessInt { return accessInt(a) }),
		profileFor(5, 32, func(a, b uint64) int32 { return int32(a) }),
		profileFor(6, 64, func(a, b uint64) int64 { return int64(a) }),
		profileFor(7, strconv.IntSize, func(a, b uint64) uint { return uint(a) }),
		profileFor(8, 8, func(a, b uint64) byte { return byte(a) }),
		profileFor(9, 16, func(a, b uint64) uint16 { return uint16(a) }),
		profileFor(10, 32, func(a, b uint64) accessUint { return accessUint(a) }),
		profileFor(11, 64, func(a, b uint64) uint64 { return a }),
		profileFor(12, strconv.IntSize, func(a, b uint64) uintptr { return uintptr(a) }),
		profileFor(13, 32, func(a, b uint64) accessFloat { return accessFloat(math.Float32frombits(uint32(a))) }),
		profileFor(14, 64, func(a, b uint64) float64 { return math.Float64frombits(a) }),
		profileFor(15, 32, func(a, b uint64) accessComplex {
			return accessComplex(complex(math.Float32frombits(uint32(a)), math.Float32frombits(uint32(b))))
		}),
		profileFor(16, 64, func(a, b uint64) complex128 { return complex(math.Float64frombits(a), math.Float64frombits(b)) }),
		profileFor(17, 0, func(a, b uint64) [2]byte { return [2]byte{byte(a), byte(b)} }),
		profileFor(18, 0, func(a, b uint64) chan int {
			if a%2 == 0 {
				return nil
			}
			return make(chan int)
		}),
		profileFor[func()](19, 0, func(a, b uint64) func() {
			if a%2 == 0 {
				return nil
			}
			return func() {}
		}),
		profileFor[any](20, 0, func(a, b uint64) any {
			if a%2 == 0 {
				return nil
			}
			return (*int)(nil)
		}),
		profileFor(21, 0, func(a, b uint64) map[int]int {
			if a%2 == 0 {
				return nil
			}
			return map[int]int{1: 2}
		}),
		profileFor(22, 0, func(a, b uint64) *int {
			if a%2 == 0 {
				return nil
			}
			return &sampleInt
		}),
		profileFor(23, 0, func(a, b uint64) []byte {
			if a%2 == 0 {
				return nil
			}
			return []byte{}
		}),
		profileFor(24, 0, func(a, b uint64) accessString { return accessString(accessText(a, b)) }),
		profileFor(25, 0, func(a, b uint64) struct{ N byte } { return struct{ N byte }{byte(a)} }),
		profileFor(26, 0, func(a, b uint64) unsafe.Pointer {
			if a%2 == 0 {
				return nil
			}
			return unsafe.Pointer(&sampleInt)
		}),
		{kind: 19, static: reflect.ValueOf((func(int) string)(nil)).Type(), method: true,
			makeValue: func(a, b uint64, route int) reflect.Value { return reflect.ValueOf(methodFixture{}).Method(0) }},
	}
}

func accessCapture(method string, kind int, f func() string) (result string) {
	defer func() {
		if p := recover(); p != nil {
			e, ok := p.(*reflect.ValueError)
			if !ok || e.Method != "reflect.Value."+method || int(e.Kind) != kind {
				panic(p)
			}
			result = fmt.Sprintf("!%d", kind)
		}
	}()
	return f()
}

func wireAccess(text string) string {
	n := make([]string, len(text))
	for i, b := range []byte(text) {
		n[i] = strconv.Itoa(int(b))
	}
	return strings.Join(n, ".")
}

func run() error {
	var input strings.Builder
	var rows, wants []string
	add := func(p valueProfile, a, b uint64, route int) {
		if p.kind == 13 || p.kind == 15 {
			// Keep binary32 finite numbers and infinities, whose widening is exact.
			if a&0x7f800000 == 0x7f800000 && a&0x7fffff != 0 {
				a &= ^uint64(0x800000)
			}
			if b&0x7f800000 == 0x7f800000 && b&0x7fffff != 0 {
				b &= ^uint64(0x800000)
			}
		}
		v := p.makeValue(a, b, route)
		nilState, method := 0, 0
		if a%2 == 0 {
			nilState = 1
		}
		if p.method {
			method = 1
		}
		name, text := "", ""
		if p.static != nil {
			name = p.static.String()
		}
		if p.kind == 24 {
			text = accessText(a, b)
		}
		var row strings.Builder
		fmt.Fprintf(&row, "%d %d %d %d %d %d %d", p.kind, p.width, a, b, nilState, method, len(name))
		for _, s := range []string{name, text} {
			for _, b := range []byte(s) {
				fmt.Fprintf(&row, " %d", b)
			}
		}
		rows = append(rows, row.String())
		input.WriteString(row.String() + "\n")
		out := []string{
			accessCapture("Int", p.kind, func() string { return strconv.FormatInt(v.Int(), 10) }),
			accessCapture("Uint", p.kind, func() string { return strconv.FormatUint(v.Uint(), 10) }),
			accessCapture("Float", p.kind, func() string { return strconv.FormatUint(math.Float64bits(v.Float()), 10) }),
			accessCapture("Complex", p.kind, func() string {
				z := v.Complex()
				return fmt.Sprintf("%d:%d", math.Float64bits(real(z)), math.Float64bits(imag(z)))
			}),
			wireAccess(v.String()), strconv.FormatBool(v.IsValid()),
			accessCapture("IsNil", p.kind, func() string { return strconv.FormatBool(v.IsNil()) }),
			strconv.Itoa(int(v.Kind())),
			accessCapture("Type", p.kind, func() string {
				t := v.Type()
				if t != p.static {
					panic(fmt.Sprintf("incorrect type identity: %v vs %v", t, p.static))
				}
				return wireAccess(t.String())
			}),
		}
		wants = append(wants, strings.Join(out, "|"))
	}
	profiles := valueProfiles()
	boundaries := []uint64{0, 1, 0x80, 0x8000, 0x80000000, 0x7fffff, 0x800000, 0x7f800000, 0xff800000,
		0x8000000000000000, 0x7ff0000000000000, 0x7ff8000000000042, 0xffffffffffffffff}
	for _, p := range profiles {
		for i, a := range boundaries {
			for route := range 3 {
				add(p, a, boundaries[len(boundaries)-1-i], route)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			add(profiles[random.IntN(len(profiles))], random.Uint64(), random.Uint64(), random.IntN(3))
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-value-accessors", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("profile %s: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic and seeded reflection accessor profiles agreed in Go and Lean\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
