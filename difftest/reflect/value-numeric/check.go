package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type numericBool bool
type numericSigned int16
type numericUnsigned uint32
type numericFloat float32
type numericComplex complex64
type numericHidden[T any] struct{ value T }

type numericFixture struct {
	v      reflect.Value
	stored func() string
}

type numericProfile struct {
	kind, width int
	fixture     func(int) numericFixture
}

func numericMake[T any](kind, width int, initial T, report func(T) string) numericProfile {
	return numericProfile{kind, width, func(route int) numericFixture {
		value := initial
		switch route {
		case 0:
			return numericFixture{reflect.ValueOf(value), func() string { return report(value) }}
		case 1:
			return numericFixture{reflect.ValueOf(&value).Elem(), func() string { return report(value) }}
		default:
			h := &numericHidden[T]{value}
			return numericFixture{reflect.ValueOf(h).Elem().Field(0), func() string { return report(h.value) }}
		}
	}}
}

func reportSigned[T ~int | ~int8 | ~int16 | ~int32 | ~int64](x T) string {
	return strconv.FormatInt(int64(x), 10)
}
func reportUnsigned[T ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr](x T) string {
	return strconv.FormatUint(uint64(x), 10)
}

func numericProfiles() []numericProfile {
	return []numericProfile{
		{0, 0, func(int) numericFixture { return numericFixture{reflect.Value{}, func() string { return "invalid" }} }},
		numericMake(1, 1, numericBool(true), func(v numericBool) string { return strconv.FormatBool(bool(v)) }),
		numericMake(2, strconv.IntSize, int(-9), reportSigned[int]), numericMake(3, 8, int8(-9), reportSigned[int8]),
		numericMake(4, 16, numericSigned(-9), reportSigned[numericSigned]), numericMake(5, 32, int32(-9), reportSigned[int32]),
		numericMake(6, 64, int64(-9), reportSigned[int64]),
		numericMake(7, strconv.IntSize, uint(9), reportUnsigned[uint]), numericMake(8, 8, byte(9), reportUnsigned[byte]),
		numericMake(9, 16, uint16(9), reportUnsigned[uint16]), numericMake(10, 32, numericUnsigned(9), reportUnsigned[numericUnsigned]),
		numericMake(11, 64, uint64(9), reportUnsigned[uint64]), numericMake(12, strconv.IntSize, uintptr(9), reportUnsigned[uintptr]),
		numericMake(13, 32, numericFloat(1), func(v numericFloat) string { return strconv.FormatUint(uint64(math.Float32bits(float32(v))), 10) }),
		numericMake(14, 64, float64(1), func(v float64) string { return strconv.FormatUint(math.Float64bits(v), 10) }),
		numericMake(15, 32, numericComplex(1+2i), func(v numericComplex) string {
			z := complex64(v)
			return fmt.Sprintf("%d:%d", math.Float32bits(real(z)), math.Float32bits(imag(z)))
		}),
		numericMake(16, 64, complex128(1+2i), func(z complex128) string {
			return fmt.Sprintf("%d:%d", math.Float64bits(real(z)), math.Float64bits(imag(z)))
		}),
		numericMake(24, 0, "text", func(s string) string { return s }),
	}
}

func numericCapture(method string, kind int, run func() string) (result string) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case *reflect.ValueError:
			if p.Method != "reflect.Value."+method || int(p.Kind) != kind {
				panic(p)
			}
			result = fmt.Sprintf("!kind%d", kind)
		case string:
			start := "reflect: reflect.Value." + method + " using "
			switch p {
			case start + "value obtained using unexported field":
				result = "!readonly"
			case start + "unaddressable value":
				result = "!unaddressable"
			default:
				panic(p)
			}
		default:
			panic(p)
		}
	}()
	return run()
}

func run() error {
	var input strings.Builder
	var rows, wants []string
	add := func(p numericProfile, route int, a, b uint64) {
		sa, sb := a, b
		if p.kind == 13 || p.kind == 15 {
			// Narrow NaN payload encodings are platform-dependent. Overflow
			// still receives the original input, including NaNs.
			if math.IsNaN(math.Float64frombits(sa)) {
				sa &= ^uint64(1 << 52)
			}
			if math.IsNaN(math.Float64frombits(sb)) {
				sb &= ^uint64(1 << 52)
			}
		}
		v := p.fixture(route).v
		if int(v.Kind()) != p.kind {
			panic("wrong fixture kind")
		}
		overflow := func(name string, fn func() bool) string {
			return numericCapture(name, p.kind, func() string { return strconv.FormatBool(fn()) })
		}
		set := func(name string, apply func(reflect.Value)) string {
			f := p.fixture(route)
			before := f.stored()
			got := numericCapture(name, p.kind, func() string { apply(f.v); return f.stored() })
			if strings.HasPrefix(got, "!") && f.stored() != before {
				panic("a failed setter changed the storage")
			}
			return got
		}
		float, imaginary := math.Float64frombits(a), math.Float64frombits(b)
		sf, si := math.Float64frombits(sa), math.Float64frombits(sb)
		row := fmt.Sprintf("%d %d %d %d %d %d %d", p.kind, p.width, route, a, b, sa, sb)
		rows = append(rows, row)
		input.WriteString(row + "\n")
		wants = append(wants, strings.Join([]string{
			overflow("OverflowComplex", func() bool { return v.OverflowComplex(complex(float, imaginary)) }),
			overflow("OverflowFloat", func() bool { return v.OverflowFloat(float) }),
			overflow("OverflowInt", func() bool { return v.OverflowInt(int64(a)) }),
			overflow("OverflowUint", func() bool { return v.OverflowUint(a) }),
			set("SetBool", func(v reflect.Value) { v.SetBool(a%2 == 1) }),
			set("SetFloat", func(v reflect.Value) { v.SetFloat(sf) }),
			set("SetComplex", func(v reflect.Value) { v.SetComplex(complex(sf, si)) }),
			set("SetInt", func(v reflect.Value) { v.SetInt(int64(a)) }),
			set("SetUint", func(v reflect.Value) { v.SetUint(a) }),
		}, "|"))
	}
	p := numericProfiles()
	max32 := math.Float64bits(math.MaxFloat32)
	boundaries := []uint64{0, 1, 127, 128, 255, 256, 32767, 32768, 65535, 65536, 1<<31 - 1, 1 << 31, 1<<32 - 1, 1 << 32,
		1<<63 - 1, 1 << 63, 1<<64 - 1, max32 - 1, max32, max32 + 1, math.Float64bits(0x1.ffffffp127),
		math.Float64bits(0x1.000001p0), math.Float64bits(0x1.000003p0),
		math.Float64bits(0x1p-149), math.Float64bits(0x1p-150), math.Float64bits(0x1.000001p-150),
		math.Float64bits(0x1p-126), math.Float64bits(math.Inf(1)), math.Float64bits(math.Inf(-1)), math.Float64bits(math.NaN())}
	for _, profile := range p {
		for i, a := range boundaries {
			for route := range 3 {
				add(profile, route, a, boundaries[len(boundaries)-1-i])
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			add(p[random.IntN(len(p))], random.IntN(3), random.Uint64(), random.Uint64())
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-value-numeric", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("profile %s: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic and seeded reflection numeric profiles agreed in Go and Lean\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
