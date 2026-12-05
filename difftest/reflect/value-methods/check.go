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

type methodNumber int

func (m methodNumber) Alpha() int   { return int(m) + 10 }
func (m methodNumber) Zeta() string { return fmt.Sprintf("z%d", m) }
func (m methodNumber) hidden() int  { return -1000 }
func (m *methodNumber) Beta(x int) int {
	if m == nil {
		return -9
	}
	return int(*m) + 20 + x
}

type methodInterface interface {
	Alpha() int
	Beta(int) int
}
type methodOther struct{ Number int }
type hiddenMethodField[T any] struct{ value T }

type methodFixture struct {
	v           reflect.Value
	pointer     *methodNumber
	nilReceiver bool
}

func wrapMethod[T any](x T, route int) reflect.Value {
	switch route {
	case 0:
		return reflect.ValueOf(x)
	case 1:
		return reflect.ValueOf(&x).Elem()
	default:
		return reflect.ValueOf(&hiddenMethodField[T]{x}).Elem().Field(0)
	}
}

func staticIface[T any](x T, route int) reflect.Value {
	if route == 0 {
		return reflect.ValueOf(struct{ Value T }{x}).Field(0)
	}
	return wrapMethod(x, route)
}

func makeMethodFixture(shape, variant, route, stored int) methodFixture {
	m := methodNumber(stored)
	f := methodFixture{pointer: &m}
	switch shape {
	case 0:
	case 1:
		f.v = wrapMethod(true, route)
	case 2:
		f.v = wrapMethod(m, route)
	case 3:
		if variant < 2 {
			f.pointer = nil
		}
		f.nilReceiver = f.pointer == nil
		f.v = wrapMethod(f.pointer, route)
	case 4:
		var x methodInterface
		if variant == 1 {
			f.pointer = nil
			x = f.pointer
		}
		if variant > 1 {
			x = f.pointer
		}
		f.nilReceiver = variant == 1
		f.v = staticIface(x, route)
	case 5:
		var x any
		switch variant {
		case 1:
			f.pointer = nil
			x = f.pointer
		case 2:
			x = m
		case 3:
			x = f.pointer
		}
		f.v = staticIface(x, route)
	case 6:
		f.v = wrapMethod(methodOther{stored}, route)
	default:
		f.v = wrapMethod(m, route).Method(0)
	}
	return f
}

func methodCapture(method string, fn func() string) (result string) {
	defer func() {
		switch x := recover().(type) {
		case nil:
		case *reflect.ValueError:
			if x.Method != "reflect.Value."+method {
				panic(x)
			}
			result = fmt.Sprintf("!kind%d", x.Kind)
		case string:
			switch x {
			case "reflect: Method index out of range":
				result = "!bounds"
			case "reflect: Method on nil interface value":
				result = "!nil-interface"
			case "reflect.Value.Interface: cannot return value obtained from unexported field or method":
				result = "!readonly"
			default:
				panic(x)
			}
		default:
			panic(x)
		}
	}()
	return fn()
}

func boxedMethodValue(v any, f methodFixture) string {
	switch m := v.(type) {
	case nil:
		return "nil"
	case bool:
		if !m {
			panic("wrong bool value")
		}
		return "bool"
	case methodNumber:
		return fmt.Sprintf("number:%d", m)
	case *methodNumber:
		if m != f.pointer {
			panic("changed pointer identity")
		}
		if m == nil {
			return "ptr:nil"
		}
		return "ptr:live"
	case methodOther:
		return fmt.Sprintf("struct:%d", m.Number)
	case func() int:
		return fmt.Sprintf("bound:%d", m())
	default:
		panic("wrong dynamic descriptor")
	}
}

func describeMethodValue(v reflect.Value, f methodFixture) string {
	if !v.IsValid() {
		return "-"
	}
	var name string
	var args []reflect.Value
	switch v.Type() {
	case reflect.TypeFor[func() int]():
		name = "Alpha"
	case reflect.TypeFor[func(int) int]():
		name = "Beta"
		args = []reflect.Value{reflect.ValueOf(3)}
	case reflect.TypeFor[func() string]():
		name = "Zeta"
	default:
		panic("wrong bound signature")
	}
	if v.CanAddr() || v.CanSet() {
		panic("bound method unexpectedly addressable")
	}
	outcome := "skip"
	if v.CanInterface() && (!f.nilReceiver || name == "Beta") {
		result := v.Call(args)
		if len(result) != 1 {
			panic("wrong bound call result count")
		}
		if name == "Zeta" {
			if result[0].Type() != reflect.TypeFor[string]() {
				panic("wrong method result type")
			}
			outcome = result[0].String()
		} else {
			if result[0].Type() != reflect.TypeFor[int]() {
				panic("wrong method result type")
			}
			outcome = strconv.FormatInt(result[0].Int(), 10)
		}
	}
	return fmt.Sprintf("%s:%t:%s", name, v.CanInterface(), outcome)
}

func observeMethod(f methodFixture, i int, name string) string {
	v := f.v
	return strings.Join([]string{
		methodCapture("Method", func() string { return describeMethodValue(v.Method(i), f) }),
		methodCapture("MethodByName", func() string { return describeMethodValue(v.MethodByName(name), f) }),
		methodCapture("NumMethod", func() string { return strconv.Itoa(v.NumMethod()) }),
		methodCapture("Interface", func() string {
			box := v.Interface()
			rep := boxedMethodValue(box, f)
			if v.Kind() == reflect.Int && v.CanSet() {
				x := v.Int()
				v.SetInt(x + 1)
				if boxedMethodValue(box, f) != rep {
					panic("Interface did not return a scalar copy")
				}
				v.SetInt(x)
			}
			return rep
		}),
		methodCapture("Elem", func() string {
			e := v.Elem()
			if !e.IsValid() {
				return "-"
			}
			var rep string
			switch e.Kind() {
			case reflect.Int:
				if e.Type() != reflect.TypeFor[methodNumber]() {
					panic("unexpected elem type")
				}
				n := e.Int()
				rep = fmt.Sprintf("number:%d", n)
				if e.CanAddr() {
					if e.Addr().Pointer() != reflect.ValueOf(f.pointer).Pointer() {
						panic("Elem changed the pointer address")
					}
					if e.CanSet() {
						e.SetInt(n + 1)
						if int64(*f.pointer) != n+1 {
							panic("Elem did not retain pointed storage")
						}
						e.SetInt(n)
					}
				}
			case reflect.Pointer:
				if e.Type() != reflect.TypeFor[*methodNumber]() || e.Pointer() != reflect.ValueOf(f.pointer).Pointer() {
					panic("wrong interface element pointer identity")
				}
				rep = "ptr:live"
				if e.IsNil() {
					rep = "ptr:nil"
				}
			default:
				panic("unexpected Elem kind")
			}
			return fmt.Sprintf("%s:%t:%t:%t", rep, e.CanAddr(), e.CanSet(), e.CanInterface())
		}),
	}, "|")
}

func run() error {
	names := []string{"Alpha", "Beta", "Zeta", "hidden", "Absent", ""}
	var input strings.Builder
	var rows, wants []string
	add := func(shape, variant, route, i, name, stored int) {
		f := makeMethodFixture(shape, variant, route, stored)
		row := fmt.Sprintf("%d %d %d %d %d %d", shape, variant, route, i, name, stored)
		rows = append(rows, row)
		input.WriteString(row + "\n")
		wants = append(wants, observeMethod(f, i, names[name]))
	}
	for shape := range 8 {
		for variant := range 4 {
			for route := range 3 {
				for i := -1; i <= 3; i++ {
					for name := range names {
						add(shape, variant, route, i, name, variant-2)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			add(random.IntN(8), random.IntN(4), random.IntN(3), random.IntN(7)-2, random.IntN(len(names)), random.IntN(1001)-500)
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-value-methods", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("profile %s: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic and seeded reflection method profiles agreed in Go and Lean\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
