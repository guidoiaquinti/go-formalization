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

type mutationBytes []byte
type mutationPointers []*int
type mutationMap map[int]int
type mutationHidden[T any] struct{ value T }

type mutationFixture struct {
	v     reflect.Value
	state func(method string, n int) string
}

func mutationWrap[T any](value T, route int) (reflect.Value, func() T) {
	switch route {
	case 0:
		return reflect.ValueOf(value), func() T { return value }
	case 1:
		return reflect.ValueOf(&value).Elem(), func() T { return value }
	default:
		h := &mutationHidden[T]{value}
		return reflect.ValueOf(h).Elem().Field(0), func() T { return h.value }
	}
}

func sliceMutation[S ~[]E, E any](s S, route int, word func(E) int) mutationFixture {
	v, get := mutationWrap(s, route)
	original := s[:cap(s)]
	start := reflect.ValueOf(s).Pointer()
	return mutationFixture{v, func(method string, n int) string {
		after := get()
		afterAddr := reflect.ValueOf(after).Pointer()
		detached := start != afterAddr
		grown := cap(after) > cap(original)
		reportCap := cap(after)
		afterBacking := after[:cap(after)]
		if grown && method == "Grow" {
			required := len(after) + n
			if cap(after) < required {
				panic("Grow did not supply the required capacity")
			}
			for i, x := range afterBacking {
				want := 0
				if i < len(original) {
					want = word(original[i])
				}
				if word(x) != want {
					panic("Grow did not retain the old backing or zero its new tail")
				}
			}
			reportCap = required
		} else if !detached {
			for i, x := range afterBacking {
				if word(x) != word(original[i]) {
					panic("slice header does not refer to original backing")
				}
			}
		}
		tokens := make([]string, len(original))
		for i, x := range original {
			tokens[i] = strconv.Itoa(word(x))
		}
		return fmt.Sprintf("%d:%d:%t:%t:%t:%s", len(after), reportCap, after == nil, detached, grown, strings.Join(tokens, "."))
	}}
}

func mapMutation(m mutationMap, route int) mutationFixture {
	v, get := mutationWrap(m, route)
	before := len(m)
	return mutationFixture{v, func(method string, _ int) string {
		after := get()
		detached := m != nil && after == nil
		if after != nil && m != nil {
			m[-1] = 17
			if after[-1] != 17 {
				panic("map lost identity")
			}
			delete(m, -1)
		}
		if method == "SetZero" && len(m) != before {
			panic("SetZero cleared the old map")
		}
		return fmt.Sprintf("%d:%t:%t", len(after), after == nil, detached)
	}}
}

func scalarMutation[T any](x T, route int) mutationFixture {
	v, get := mutationWrap(x, route)
	return mutationFixture{v, func(string, int) string {
		value := get()
		return strconv.FormatBool(reflect.ValueOf(&value).Elem().IsZero())
	}}
}

func mutationFamily(shape, length, capacity, route int) mutationFixture {
	switch shape {
	case 0:
		return mutationFixture{reflect.Value{}, func(string, int) string { return "invalid" }}
	case 1:
		var s mutationBytes
		if capacity != 0 {
			s = make(mutationBytes, capacity)
			for i := range s {
				s[i] = byte(i + 1)
			}
		}
		return sliceMutation(s[:length], route, func(x byte) int { return int(x) })
	case 2:
		var s mutationPointers
		if capacity != 0 {
			s = make(mutationPointers, capacity)
			for i := range s {
				n := i + 1
				s[i] = &n
			}
		}
		return sliceMutation(s[:length], route, func(x *int) int {
			if x == nil {
				return 0
			}
			return *x
		})
	case 3:
		var m mutationMap
		if capacity != 0 {
			m = make(mutationMap, length)
			for i := range length {
				m[i+1] = i + 1
			}
		}
		return mapMutation(m, route)
	case 4:
		return scalarMutation(length != 0, route)
	case 5:
		return scalarMutation(-length, route)
	case 6:
		return scalarMutation(strings.Repeat("x", length), route)
	case 7:
		return scalarMutation([2]int{length, 0}, route)
	case 8:
		var pointer *int
		if length != 0 {
			pointer = &length
		}
		return scalarMutation(pointer, route)
	case 9:
		var c chan int
		if length != 0 {
			c = make(chan int, 1)
			c <- 1
		}
		return scalarMutation(c, route)
	case 10:
		return scalarMutation(struct {
			A int
			B bool
		}{length, length != 0}, route)
	case 11:
		var x any
		if length != 0 {
			x = (*int)(nil)
		}
		if route == 0 {
			// ValueOf would unwrap this interface. A struct copy projects a
			// nonaddressable field that retains its static interface type.
			c := struct{ Value any }{x}
			return mutationFixture{reflect.ValueOf(c).Field(0), func(string, int) string { return strconv.FormatBool(c.Value == nil) }}
		}
		return scalarMutation(x, route)
	default:
		var f func()
		if length != 0 {
			f = func() {}
		}
		return scalarMutation(f, route)
	}
}

func mutationCapture(method string, v reflect.Value, fn func() string) (result string) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case *reflect.ValueError:
			if p.Method != "reflect.Value."+method || p.Kind != v.Kind() {
				panic(p)
			}
			result = fmt.Sprintf("!kind%d", p.Kind)
		case string:
			start := "reflect: reflect.Value." + method + " using "
			switch p {
			case start + "value obtained using unexported field":
				result = "!readonly"
			case start + "unaddressable value":
				result = "!unaddressable"
			case "reflect: slice length out of range in SetLen", "reflect: slice capacity out of range in SetCap":
				result = "!bounds"
			case "reflect.Value.Grow: negative len":
				result = "!negative"
			case "reflect.Value.Grow: slice overflow":
				result = "!overflow"
			default:
				panic(p)
			}
		default:
			panic(p)
		}
	}()
	return fn()
}

func run() error {
	var input strings.Builder
	var rows, wants []string
	add := func(shape, length, capacity, route, n int) {
		kind := [13]int{0, 23, 23, 21, 1, 2, 24, 17, 22, 18, 25, 20, 19}[shape]
		nilValue, zero := 0, 0
		if capacity == 0 {
			nilValue = 1
		}
		if length == 0 {
			zero = 1
		}
		clen, ccap := length, capacity
		if kind == 21 {
			ccap = 0
		}
		if kind != 21 && kind != 23 {
			clen, ccap = 0, 0
		}
		row := fmt.Sprintf("%d %d %d %d %d %d %d %d", kind, clen, ccap, nilValue, zero, route, n, strconv.IntSize)
		rows = append(rows, row)
		input.WriteString(row + "\n")
		apply := func(method string, fn func(reflect.Value)) string {
			f := mutationFamily(shape, length, capacity, route)
			if int(f.v.Kind()) != kind {
				panic("wrong fixture kind")
			}
			before := f.state("", 0)
			got := mutationCapture(method, f.v, func() string { fn(f.v); return f.state(method, n) })
			if strings.HasPrefix(got, "!") && f.state("", 0) != before {
				panic("failed mutation changed the storage")
			}
			return got
		}
		wants = append(wants, strings.Join([]string{
			apply("SetLen", func(v reflect.Value) { v.SetLen(n) }),
			apply("SetCap", func(v reflect.Value) { v.SetCap(n) }),
			apply("Grow", func(v reflect.Value) { v.Grow(n) }),
			apply("Clear", func(v reflect.Value) { v.Clear() }),
			apply("SetZero", func(v reflect.Value) { v.SetZero() }),
		}, "|"))
	}
	for shape := range 13 {
		for _, capacity := range []int{0, 1, 5, 8} {
			for length := 0; length <= capacity; length++ {
				for route := range 3 {
					for _, n := range []int{-3, -1, 0, 1, 5, 8, 9, 16} {
						add(shape, length, capacity, route, n)
					}
					if length > 0 || shape > 2 || shape == 0 || route != 1 {
						add(shape, length, capacity, route, math.MaxInt)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			capacity := random.IntN(33)
			add(random.IntN(13), random.IntN(capacity+1), capacity, random.IntN(3), random.IntN(65)-2)
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-value-mutation", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("profile %s: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic and seeded reflection mutation profiles agreed in Go and Lean\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
