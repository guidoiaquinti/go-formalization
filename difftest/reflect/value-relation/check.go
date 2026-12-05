package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"reflect"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type relationInt int
type relationStruct struct {
	N int
	X any
}
type relationHidden[T any] struct{ value T }

var relationPointers = [3]relationInt{1, 2, 3}

type relationFixture struct {
	value  reflect.Value
	native any
	zero   bool
}

func relationWrap[T any](x T, hidden bool) reflect.Value {
	if hidden {
		return reflect.ValueOf(&relationHidden[T]{x}).Elem().Field(0)
	}
	return reflect.ValueOf(&x).Elem()
}

func floatFixture(variant, x int) float64 {
	switch variant {
	case 0:
		return 0
	case 1:
		return math.Copysign(0, -1)
	case 2:
		return math.Float64frombits(0x7ff8000000000034)
	default:
		return float64(x)
	}
}

func innerRelation(variant, x int) any {
	switch variant {
	case 0:
		return nil
	case 1:
		return []byte(nil)
	case 2:
		return x
	default:
		return &relationPointers[0]
	}
}

func makeRelation(shape, variant, x int, hidden bool) relationFixture {
	n := x
	if variant == 0 {
		n = 0
	}
	var f relationFixture
	switch shape {
	case 0:
	case 1:
		b := variant%2 != 0
		f = relationFixture{relationWrap(b, hidden), b, !b}
	case 2:
		f = relationFixture{relationWrap(n, hidden), n, n == 0}
	case 3:
		v := relationInt(n)
		f = relationFixture{relationWrap(v, hidden), v, v == 0}
	case 4:
		v := floatFixture(variant, x)
		f = relationFixture{relationWrap(v, hidden), v, v == 0}
	case 5:
		s := []string{"", "A", "é", "\xff"}[variant]
		f = relationFixture{relationWrap(s, hidden), s, s == ""}
	case 6:
		v := [][]byte{nil, {}, {65, 195, 169}, {255, 50}}[variant]
		f = relationFixture{relationWrap(v, hidden), v, v == nil}
	case 7:
		v := [][]rune{nil, {}, {'A', 'é'}, {-1}}[variant]
		f = relationFixture{relationWrap(v, hidden), v, v == nil}
	case 8:
		var v *relationInt
		if variant > 0 {
			v = &relationPointers[variant-1]
		}
		f = relationFixture{relationWrap(v, hidden), v, v == nil}
	case 9:
		var v map[int]int
		if variant > 0 {
			v = map[int]int{x: 1}
		}
		f = relationFixture{relationWrap(v, hidden), v, v == nil}
	case 10:
		var v func()
		if variant > 0 {
			v = func() {}
		}
		f = relationFixture{relationWrap(v, hidden), v, v == nil}
	case 11:
		v := innerRelation(variant, x)
		f = relationFixture{relationWrap(v, hidden), v, v == nil}
	case 12:
		v := [2]any{n, innerRelation(variant, x)}
		f = relationFixture{relationWrap(v, hidden), v, false}
	case 13:
		v := relationStruct{n, innerRelation(variant, x)}
		f = relationFixture{relationWrap(v, hidden), v, v.N == 0 && v.X == nil}
	case 14:
		v := [0][]byte{}
		f = relationFixture{relationWrap(v, hidden), v, true}
	case 15:
		v := [2]float64{math.Copysign(0, -1), floatFixture(variant, x)}
		f = relationFixture{relationWrap(v, hidden), v, v[1] == 0}
	case 16:
		v := [0]struct{ S []int }{}
		f = relationFixture{relationWrap(v, hidden), v, true}
	case 17:
		v := [0][1][]int{}
		f = relationFixture{relationWrap(v, hidden), v, true}
	case 18:
		v := [0]struct{ N int }{}
		f = relationFixture{relationWrap(v, hidden), v, true}
	case 19, 20:
		type staticAggregate struct {
			N int
			S []byte
		}
		v := staticAggregate{N: x}
		if variant != 0 {
			v.S = []byte{1}
		}
		if shape == 19 {
			f = relationFixture{relationWrap(v, hidden), v, x == 0 && v.S == nil}
		} else {
			a := [2]staticAggregate{v}
			f = relationFixture{relationWrap(a, hidden), a, x == 0 && v.S == nil}
		}
	case 21:
		v := [0]any{}
		f = relationFixture{relationWrap(v, hidden), v, true}
	default:
		v := struct {
			S []byte
			N int
		}{N: x}
		if variant != 0 {
			v.S = []byte{1}
		}
		f = relationFixture{relationWrap(v, hidden), v, x == 0 && v.S == nil}
	}
	return f
}

func relationCapture(mode string, fn func() string) (result string) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case *reflect.ValueError:
			if p.Method != "reflect.Value.IsZero" || p.Kind != reflect.Invalid {
				panic(p)
			}
			result = "!invalid"
		case runtime.Error:
			switch {
			case strings.Contains(p.Error(), "comparing uncomparable type") && mode == "equal":
				result = "!uncomparable"
			case strings.Contains(p.Error(), "nil pointer dereference") && (mode == "invalid" || mode == "nil-target"):
				result = "!" + mode
			default:
				panic(p)
			}
		case string:
			switch {
			case strings.HasPrefix(p, "reflect.Value.Equal: values of type ") && strings.HasSuffix(p, " are not comparable"):
				result = "!uncomparable"
			case strings.HasPrefix(p, "reflect.Value.Convert: value of type ") && strings.Contains(p, " cannot be converted to type "):
				result = "!type"
			case strings.HasPrefix(p, "reflect: cannot convert slice with length "):
				result = "!short-array"
			default:
				panic(p)
			}
		default:
			panic(p)
		}
	}()
	return fn()
}

func conversionTargets() []reflect.Type {
	return []reflect.Type{nil, reflect.TypeFor[bool](), reflect.TypeFor[relationInt](), reflect.TypeFor[uint8](),
		reflect.TypeFor[float64](), reflect.TypeFor[string](), reflect.TypeFor[[]byte](), reflect.TypeFor[[]rune](),
		reflect.TypeFor[[2]byte](), reflect.TypeFor[*[2]byte](), reflect.TypeFor[any](), reflect.TypeFor[*int]()}
}

func conversionOracle(shape, target int, v any) (any, string) {
	if target == 0 {
		return nil, "!nil-target"
	}
	if shape == 0 {
		return nil, "!invalid"
	}
	if target == 10 {
		return v, "boxed"
	}
	if shape == 11 {
		return nil, "!type"
	}
	switch x := v.(type) {
	case bool:
		if target == 1 {
			return x, ""
		}
	case int, relationInt:
		n, ok := x.(int)
		if !ok {
			n = int(x.(relationInt))
		}
		switch target {
		case 2:
			return relationInt(n), ""
		case 3:
			return uint8(n), ""
		case 4:
			return float64(n), ""
		case 5:
			return string(rune(n)), ""
		}
	case float64:
		switch target {
		case 2:
			return relationInt(x), ""
		case 3:
			return uint8(x), ""
		case 4:
			return x, ""
		}
	case string:
		switch target {
		case 5:
			return x, ""
		case 6:
			return []byte(x), ""
		case 7:
			return []rune(x), ""
		}
	case []byte:
		switch target {
		case 5:
			return string(x), ""
		case 6:
			return x, ""
		case 8, 9:
			if len(x) < 2 {
				return nil, "!short-array"
			}
			if target == 8 {
				return [2]byte(x), ""
			}
			return (*[2]byte)(x), ""
		}
	case []rune:
		if target == 7 {
			return x, ""
		}
		if target == 5 {
			return string(x), ""
		}
	case *relationInt:
		if target == 11 {
			return (*int)(x), ""
		}
	}
	return nil, "!type"
}

func relationWire[T ~byte | ~int32](xs []T) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.FormatInt(int64(x), 10)
	}
	return strings.Join(parts, ".")
}

func conversionText(x any) string {
	switch t := x.(type) {
	case bool:
		return strconv.FormatBool(t)
	case relationInt:
		return strconv.Itoa(int(t))
	case uint8:
		return strconv.Itoa(int(t))
	case float64:
		if math.IsNaN(t) {
			return "nan"
		}
		return strconv.FormatFloat(t, 'f', 0, 64)
	case string:
		return relationWire([]byte(t))
	case []byte:
		return relationWire(t)
	case []rune:
		return relationWire(t)
	case [2]byte:
		return relationWire(t[:])
	case *[2]byte:
		return relationWire(t[:])
	case *int:
		if t == nil {
			return "nil"
		}
		return "live"
	default:
		panic("unhandled conversion result type")
	}
}

func observeConvert(f relationFixture, shape, target int, types []reflect.Type) string {
	want, expected := conversionOracle(shape, target, f.native)
	mode := "convert"
	if target == 0 {
		mode = "nil-target"
	} else if shape == 0 {
		mode = "invalid"
	}
	out := relationCapture(mode, func() string {
		converted := f.value.Convert(types[target])
		if converted.Type() != types[target] {
			panic("conversion returned wrong descriptor")
		}
		if converted.CanAddr() {
			panic("conversion result is addressable")
		}
		if expected == "boxed" {
			if converted.CanInterface() {
				got := converted.Interface()
				if reflect.TypeOf(got) != reflect.TypeOf(want) {
					panic("interface conversion changed the dynamic descriptor")
				}
				equal := reflect.DeepEqual(got, want)
				switch x := got.(type) {
				case func():
					equal = reflect.ValueOf(x).Pointer() == reflect.ValueOf(want).Pointer()
				case float64:
					equal = math.Float64bits(x) == math.Float64bits(want.(float64))
				case [2]float64:
					z := want.([2]float64)
					equal = math.Float64bits(x[0]) == math.Float64bits(z[0]) && math.Float64bits(x[1]) == math.Float64bits(z[1])
				}
				if !equal {
					panic("interface conversion changed the dynamic value")
				}
			}
			return fmt.Sprintf("%d:boxed:%t:boxed", target, converted.IsNil())
		}
		if expected != "" {
			panic("conversion unexpectedly accepted")
		}
		received := converted.Interface()
		text := conversionText(received)
		if text != conversionText(want) {
			panic("conversion disagrees with a native conversion")
		}
		storage := "value"
		nilResult := false
		switch got := received.(type) {
		case []byte:
			nilResult = got == nil
			switch src := f.native.(type) {
			case []byte:
				storage = "alias"
				if len(src) > 0 && &src[0] != &got[0] {
					panic("byte slice conversion changed backing storage")
				}
			case string:
				storage = "copy"
			}
		case []rune:
			nilResult = got == nil
			switch src := f.native.(type) {
			case []rune:
				storage = "alias"
				if len(src) > 0 && &src[0] != &got[0] {
					panic("rune slice conversion changed backing storage")
				}
			case string:
				storage = "copy"
			}
		case string:
			switch src := f.native.(type) {
			case []byte:
				storage = "copy"
				if len(src) > 0 {
					old := src[0]
					src[0] ^= 0xff
					stable := conversionText(got) == text
					src[0] = old
					if !stable {
						panic("string conversion shares byte storage")
					}
				}
			case []rune:
				storage = "copy"
			}
		case *[2]byte:
			storage = "alias"
			src := f.native.([]byte)
			old := src[0]
			got[0] ^= 0xff
			if src[0] != old^0xff {
				panic("array pointer did not alias its slice")
			}
			got[0] = old
		case [2]byte:
			storage = "copy"
			src := f.native.([]byte)
			old := src[0]
			src[0] ^= 0xff
			if got[0] != old {
				panic("array conversion did not copy")
			}
			src[0] = old
		case *int:
			storage = "alias"
			nilResult = got == nil
			if got != want.(*int) {
				panic("converted pointer changed identity")
			}
		}
		return fmt.Sprintf("%d:%s:%t:%s", target, storage, nilResult, text)
	})
	if expected != "" && expected != "boxed" && out != expected {
		panic(fmt.Sprintf("conversion status %s, expected %s", out, expected))
	}
	return out
}

// These cases explicitly separate the pinned Comparable result, the native
// equality contract, and Value.Equal's ordered traversal. In particular,
// native equality rejects a statically uncomparable aggregate even when
// Value.Equal can return before reaching its uncomparable member.
type focusedRelation struct {
	s, t, v, w, x, y             int
	comparable, nativeComparable bool
	equal, nativeEqual           string
}

var focusedRelations = []focusedRelation{
	{16, 16, 0, 0, 0, 0, true, false, "!uncomparable", "!uncomparable"},
	{17, 17, 0, 0, 0, 0, true, false, "!uncomparable", "!uncomparable"},
	{18, 18, 0, 0, 0, 0, true, true, "true", "true"},
	{14, 14, 0, 0, 0, 0, false, false, "!uncomparable", "!uncomparable"},
	{21, 21, 0, 0, 0, 0, true, true, "true", "true"},
	{16, 17, 0, 0, 0, 0, true, false, "false", "false"},
	{19, 19, 0, 1, 1, 2, false, false, "false", "!uncomparable"},
	{19, 19, 0, 1, 1, 1, false, false, "!uncomparable", "!uncomparable"},
	{20, 20, 1, 0, 1, 2, false, false, "false", "!uncomparable"},
	{20, 20, 1, 0, 1, 1, false, false, "!uncomparable", "!uncomparable"},
	{22, 22, 0, 1, 1, 2, false, false, "!uncomparable", "!uncomparable"},
	{11, 3, 2, 2, 7, 7, true, true, "false", "false"},
	{11, 2, 2, 2, 7, 7, true, true, "true", "true"},
	{12, 12, 3, 3, 1, 1, true, true, "true", "true"},
	{12, 12, 1, 1, 1, 2, false, false, "false", "false"},
	{13, 13, 1, 1, 1, 1, false, false, "!uncomparable", "!uncomparable"},
}

func (c focusedRelation) observe() (string, string, error) {
	left, right := makeRelation(c.s, c.v, c.x, false), makeRelation(c.t, c.w, c.y, true)
	row := fmt.Sprintf("%d %d %d %d %d %d", c.s, c.t, c.v, c.w, c.x, c.y)
	observedComparable := left.value.Comparable()
	nativeComparable := relationCapture("equal", func() string { return strconv.FormatBool(left.native == left.native) }) != "!uncomparable"
	observedEqual := relationCapture("equal", func() string { return strconv.FormatBool(left.value.Equal(right.value)) })
	nativeEqual := relationCapture("equal", func() string { return strconv.FormatBool(left.native == right.native) })
	if observedComparable != c.comparable || nativeComparable != c.nativeComparable ||
		observedEqual != c.equal || nativeEqual != c.nativeEqual {
		return "", "", fmt.Errorf("focused profile %s: pinned Comparable=%t Equal=%s, native comparable=%t equal=%s; want pinned %t/%s and native %t/%s",
			row, observedComparable, observedEqual, nativeComparable, nativeEqual, c.comparable, c.equal, c.nativeComparable, c.nativeEqual)
	}
	return row, fmt.Sprintf("%t|%s", observedComparable, observedEqual), nil
}

func run() error {
	var input strings.Builder
	var rows, wants []string
	types := conversionTargets()
	add := func(s, t, v, w, x, y, target int) {
		if s == 4 && ((v == 2 && (target == 2 || target == 3)) || (target == 3 && v == 3 && (x < 0 || x > 255))) {
			target = 7
		}
		left, right := makeRelation(s, v, x, false), makeRelation(t, w, y, true)
		row := fmt.Sprintf("%d %d %d %d %d %d %d", s, t, v, w, x, y, target)
		rows = append(rows, row)
		input.WriteString(row + "\n")
		comparable := left.value.Comparable()
		nativeComparable := relationCapture("equal", func() string { _ = left.native == left.native; return "ok" }) == "ok"
		if s != 0 && comparable != nativeComparable {
			panic("Comparable disagrees with native comparison")
		}
		equal := relationCapture("equal", func() string { return strconv.FormatBool(left.value.Equal(right.value)) })
		native := relationCapture("equal", func() string { return strconv.FormatBool(left.native == right.native) })
		if equal != native {
			panic(fmt.Sprintf("Equal disagrees with native comparison for %s: %s vs %s", row, equal, native))
		}
		zero := relationCapture("zero", func() string { return strconv.FormatBool(left.value.IsZero()) })
		if s != 0 && zero != strconv.FormatBool(left.zero) {
			panic(fmt.Sprintf("IsZero disagrees with typed zero state for %s", row))
		}
		wants = append(wants, fmt.Sprintf("%s|%t|%s|%s", observeConvert(left, s, target, types), comparable, equal, zero))
	}
	for s := range 16 {
		for t := range 16 {
			for v := range 4 {
				for w := range 4 {
					add(s, t, v, w, v-2, w-2, (s+t+v+w)%12)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			add(random.IntN(16), random.IntN(16), random.IntN(4), random.IntN(4), random.IntN(601)-300, random.IntN(601)-300, random.IntN(12))
		}
	}
	for _, c := range focusedRelations {
		row, want, err := c.observe()
		if err != nil {
			return err
		}
		rows = append(rows, row)
		input.WriteString(row + "\n")
		wants = append(wants, want)
	}
	for variant, want := range []bool{true, false, false} {
		var fixture struct {
			Slices  [2][]byte
			Dynamic any
		}
		switch variant {
		case 1:
			fixture.Slices[1] = []byte{}
		case 2:
			fixture.Dynamic = []byte(nil)
		}
		if reflect.ValueOf(fixture).IsZero() != want {
			return fmt.Errorf("nested IsZero profile %d did not match typed zero state", variant)
		}
		row := fmt.Sprintf("23 %d", variant)
		rows = append(rows, row)
		input.WriteString(row + "\n")
		wants = append(wants, strconv.FormatBool(want))
	}
	for i, got := range check.LeanRows("godiff-reflect-value-relation", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("profile %s: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic and seeded reflection relation profiles agreed in Go and Lean\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
