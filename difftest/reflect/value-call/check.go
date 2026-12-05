package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type callNumber int
type callNumbers []callNumber
type hiddenCallField[T any] struct{ value T }

func hideCall[T any](v T) reflect.Value {
	return reflect.ValueOf(&hiddenCallField[T]{v}).Elem().Field(0)
}

type callTrace struct {
	fail     bool
	sentinel *int
	trace    string
}

func (c *callTrace) fixed(a callNumber, b int) (callNumber, string) {
	c.trace = fmt.Sprintf("fixed:%d:%d", a, b)
	if c.fail {
		panic(c.sentinel)
	}
	return 2*a + callNumber(b), fmt.Sprintf("fixed%d", int(a)-b)
}

func (c *callTrace) zero() {
	c.trace = "zero"
	if c.fail {
		panic(c.sentinel)
	}
}

func (c *callTrace) variadic(bias callNumber, head callNumber, xs ...callNumber) (callNumber, int, bool) {
	parts := make([]string, len(xs))
	sum := head + bias
	for i, x := range xs {
		parts[i] = strconv.Itoa(int(x))
		sum += x
	}
	c.trace = fmt.Sprintf("var:%d:%t:%s", head, xs == nil, strings.Join(parts, "."))
	if len(xs) > 0 {
		if xs[0] == -77 {
			xs[0] = -78
		} else {
			xs[0] = -77
		}
	}
	if c.fail {
		panic(c.sentinel)
	}
	return sum, len(xs), xs == nil
}

type callReceiver struct {
	trace *callTrace
	bias  callNumber
}

func (r *callReceiver) Evaluate(head callNumber, xs ...callNumber) (callNumber, int, bool) {
	return r.trace.variadic(r.bias, head, xs...)
}

func callFunction(fn int, hidden bool, c *callTrace) reflect.Value {
	switch fn {
	case 0:
		return reflect.Value{}
	case 1:
		return reflect.ValueOf(true)
	case 2:
		var f func(callNumber, int) (callNumber, string)
		if hidden {
			return hideCall(f)
		}
		return reflect.ValueOf(f)
	case 3:
		if hidden {
			return hideCall(c.fixed)
		}
		return reflect.ValueOf(c.fixed)
	case 4:
		f := func(head callNumber, xs ...callNumber) (callNumber, int, bool) { return c.variadic(0, head, xs...) }
		if hidden {
			return hideCall(f)
		}
		return reflect.ValueOf(f)
	case 5:
		r := &callReceiver{c, 33}
		if hidden {
			return hideCall(r).Method(0)
		}
		return reflect.ValueOf(r).Method(0)
	default:
		if hidden {
			return hideCall(c.zero)
		}
		return reflect.ValueOf(c.zero)
	}
}

func callArguments(mode int, a, b, c callNumber) ([]reflect.Value, []callNumber) {
	x, y, z := reflect.ValueOf(a), reflect.ValueOf(b), reflect.ValueOf(c)
	switch mode {
	case 0:
		return nil, nil
	case 1:
		return []reflect.Value{x}, nil
	case 2:
		return []reflect.Value{x, y}, nil
	case 3:
		return []reflect.Value{x, y, z}, nil
	case 4:
		return []reflect.Value{x, reflect.ValueOf(int(b))}, nil
	case 5:
		return []reflect.Value{reflect.ValueOf(int(a)), reflect.ValueOf(int(b))}, nil
	case 6:
		return []reflect.Value{x, {}}, nil
	case 7:
		return []reflect.Value{hideCall(a), y}, nil
	case 8:
		return []reflect.Value{x, hideCall(b)}, nil
	case 9, 13, 16:
		backing := []callNumber{b, c}
		v := reflect.ValueOf(backing)
		if mode == 13 {
			v = hideCall(backing)
		}
		if mode == 16 {
			v = reflect.ValueOf(callNumbers(backing))
		}
		return []reflect.Value{x, v}, backing
	case 10:
		return []reflect.Value{x, reflect.ValueOf([]callNumber(nil))}, nil
	case 11:
		return []reflect.Value{x, reflect.ValueOf([]callNumber{})}, nil
	case 12:
		return []reflect.Value{x, reflect.ValueOf([]int{int(b), int(c)})}, nil
	case 14:
		return []reflect.Value{{}, reflect.ValueOf(int(b))}, nil
	default:
		return []reflect.Value{x, reflect.ValueOf(int(b)), {}}, nil
	}
}

func callCapture(method string, fn int, c *callTrace, run func() string) (result string) {
	defer func() {
		switch x := recover().(type) {
		case nil:
		case *int:
			if x != c.sentinel {
				panic(x)
			}
			result = "!callback"
		case *reflect.ValueError:
			if x.Method != "reflect.Value."+method || (fn == 0 && x.Kind != reflect.Invalid) || (fn == 1 && x.Kind != reflect.Bool) {
				panic(x)
			}
			result = fmt.Sprintf("!kind%d", x.Kind)
		case string:
			start := "reflect: " + method
			switch {
			case x == "reflect.Value.Call: call of nil function":
				result = "!nil"
			case x == "reflect: CallSlice of non-variadic function":
				result = "!nonvariadic"
			case x == start+" with too few input arguments":
				result = "!few"
			case x == start+" with too many input arguments":
				result = "!many"
			case x == start+" using zero Value argument":
				result = "!zero"
			case strings.HasPrefix(x, start+" using ") && strings.Contains(x, " as type "):
				result = "!type"
			case strings.HasPrefix(x, "reflect: cannot use ") && strings.HasSuffix(x, " in "+method):
				result = "!tail-type"
			case x == "reflect: reflect.Value."+method+" using value obtained using unexported field":
				result = "!readonly"
			case x == "reflect: reflect.Value.Set using value obtained using unexported field":
				result = "!readonly-tail"
			default:
				panic(x)
			}
		default:
			panic(x)
		}
	}()
	return run()
}

func observeCall(fn int, hidden, fail bool, mode int, a, b, c callNumber, method string) string {
	trace := &callTrace{fail: fail, sentinel: new(int), trace: "-"}
	f := callFunction(fn, hidden, trace)
	args, backing := callArguments(mode, a, b, c)
	result := callCapture(method, fn, trace, func() string {
		var out []reflect.Value
		if method == "Call" {
			out = f.Call(args)
		} else {
			out = f.CallSlice(args)
		}
		if fn == 6 {
			if len(out) != 0 {
				panic("zero-result function produced values")
			}
			return "empty"
		}
		if out[0].Type() != reflect.TypeFor[callNumber]() || out[0].CanAddr() {
			panic("wrong result identity or addressability")
		}
		if fn == 3 {
			if len(out) != 2 || out[1].Type() != reflect.TypeFor[string]() {
				panic("wrong fixed result descriptors")
			}
			return fmt.Sprintf("%d:%s", out[0].Int(), out[1].String())
		}
		if len(out) != 3 || out[1].Type() != reflect.TypeFor[int]() || out[2].Type() != reflect.TypeFor[bool]() {
			panic("wrong variadic result descriptors")
		}
		return fmt.Sprintf("%d:%d:%t", out[0].Int(), out[1].Int(), out[2].Bool())
	})
	alias := "-"
	if len(backing) > 0 {
		if len(backing) != 2 || backing[1] != c {
			panic("call changed the second slice element")
		}
		if backing[0] != b {
			alias = strconv.Itoa(int(backing[0]))
		}
	}
	return result + ":" + trace.trace + ":" + alias
}

func run() error {
	var input strings.Builder
	var rows, wants []string
	add := func(fn, hidden, fail, mode int, a, b, c callNumber) {
		row := fmt.Sprintf("%d %d %d %d %d %d %d", fn, hidden, fail, mode, a, b, c)
		rows = append(rows, row)
		input.WriteString(row + "\n")
		wants = append(wants, observeCall(fn, hidden == 1, fail == 1, mode, a, b, c, "Call")+"|"+
			observeCall(fn, hidden == 1, fail == 1, mode, a, b, c, "CallSlice"))
	}
	for fn := range 7 {
		for hidden := range 2 {
			for fail := range 2 {
				for mode := range 17 {
					for _, n := range []callNumber{-77, -1, 0, 1, 77} {
						add(fn, hidden, fail, mode, n, n+1, n-1)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			add(random.IntN(7), random.IntN(2), random.IntN(2), random.IntN(17),
				callNumber(random.IntN(601)-300), callNumber(random.IntN(601)-300), callNumber(random.IntN(601)-300))
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-value-call", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("profile %s: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic and seeded reflection call profiles agreed in Go and Lean\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
