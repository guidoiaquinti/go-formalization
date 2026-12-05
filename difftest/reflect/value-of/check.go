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

type namedInt int
type wrapper struct{ Number int }

type fixture struct {
	input        any
	descriptor   int
	nilReference bool
	payload      int
	identity     int
}

var descriptors = []reflect.Type{
	nil, reflect.TypeFor[int](), reflect.TypeFor[namedInt](), reflect.TypeFor[string](),
	reflect.TypeFor[wrapper](), reflect.TypeFor[*int](), reflect.TypeFor[[]int](),
	reflect.TypeFor[map[int]int](), reflect.TypeFor[func()](), reflect.TypeFor[chan int](),
}

func makeFixture(shape, n int) fixture {
	switch shape {
	case 0:
		return fixture{}
	case 1:
		return fixture{input: n, descriptor: 1, payload: n}
	case 2:
		return fixture{input: namedInt(n), descriptor: 2, payload: n}
	case 3:
		return fixture{input: strconv.Itoa(n), descriptor: 3, payload: n}
	case 4:
		return fixture{input: wrapper{n}, descriptor: 4, payload: n}
	case 5:
		return fixture{input: (*int)(nil), descriptor: 5, nilReference: true}
	case 6:
		return fixture{input: &n, descriptor: 5, payload: n, identity: 1}
	case 7:
		return fixture{input: []int(nil), descriptor: 6, nilReference: true}
	case 8:
		return fixture{input: []int{n}, descriptor: 6, payload: n, identity: 1}
	case 9:
		return fixture{input: map[int]int(nil), descriptor: 7, nilReference: true}
	case 10:
		return fixture{input: (func())(nil), descriptor: 8, nilReference: true}
	case 11:
		return fixture{input: (chan int)(nil), descriptor: 9, nilReference: true}
	default:
		panic("unknown ValueOf fixture shape")
	}
}

func observe(f fixture) (string, error) {
	v := reflect.ValueOf(f.input)
	valid, descriptor, payload, nilReference, canInterface, identity := v.IsValid(), 0, 0, false, false, 0
	if valid {
		descriptor = f.descriptor
		if descriptor == 0 || v.Type() != descriptors[descriptor] {
			return "", fmt.Errorf("ValueOf changed the dynamic descriptor to %v", v.Type())
		}
		canInterface = v.CanInterface()
		if !canInterface {
			return "", fmt.Errorf("ValueOf blocked Interface for %v", v.Type())
		}
		switch received := v.Interface().(type) {
		case int:
			payload = received
		case namedInt:
			payload = int(received)
		case string:
			if received != f.input.(string) {
				return "", fmt.Errorf("ValueOf changed string to %q", received)
			}
			payload, _ = strconv.Atoi(received)
		case wrapper:
			payload = received.Number
		case *int:
			nilReference = v.IsNil() && received == nil
			if received != nil {
				if received != f.input.(*int) {
					return "", fmt.Errorf("ValueOf changed pointer identity")
				}
				payload, identity = *received, 1
			}
		case []int:
			nilReference = v.IsNil() && received == nil
			if received != nil {
				source := f.input.([]int)
				if len(received) != len(source) || cap(received) != cap(source) || &received[0] != &source[0] {
					return "", fmt.Errorf("ValueOf changed slice header or backing array")
				}
				payload, identity = received[0], 1
			}
		case map[int]int:
			nilReference = v.IsNil() && received == nil
		case func():
			nilReference = v.IsNil() && received == nil
		case chan int:
			nilReference = v.IsNil() && received == nil
		default:
			return "", fmt.Errorf("ValueOf returned unexpected Interface type %T", received)
		}
	} else if v.Kind() != reflect.Invalid {
		return "", fmt.Errorf("invalid Value has kind %v", v.Kind())
	}
	if valid != (f.descriptor != 0) || descriptor != f.descriptor || payload != f.payload ||
		nilReference != f.nilReference || canInterface != valid || v.CanAddr() || v.CanSet() || identity != f.identity {
		return "", fmt.Errorf("ValueOf changed fixture %+v", f)
	}
	return fmt.Sprintf("%t %d %d %t %t %t %t %d", valid, descriptor, payload, nilReference, canInterface, v.CanAddr(), v.CanSet(), identity), nil
}

func run() error {
	var input strings.Builder
	var rows []string
	add := func(shape, n int) error {
		want, err := observe(makeFixture(shape, n))
		if err != nil {
			return fmt.Errorf("shape=%d payload=%d: %w", shape, n, err)
		}
		fmt.Fprintf(&input, "%d %d\n", shape, n)
		rows = append(rows, want)
		return nil
	}
	for shape := range 12 {
		for _, n := range []int{-32768, -1, 0, 1, 32767} {
			if err := add(shape, n); err != nil {
				return err
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 17000 {
			if err := add(random.IntN(12), random.IntN(65536)-32768); err != nil {
				return err
			}
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-value-of", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d ValueOf fixtures.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
