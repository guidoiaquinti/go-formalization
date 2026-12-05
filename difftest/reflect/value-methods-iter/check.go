package main

import (
	"fmt"
	"log"
	"reflect"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type box int

func (b box) Alpha(n int) int { return int(b) + n }
func (b box) Zulu(n int) int  { return 3*int(b) - n }
func (b *box) Middle(n int) int {
	*b += box(n)
	return int(*b)
}
func (b box) hidden() int { return int(b) }

type public interface {
	Alpha(int) int
	Zulu(int) int
}

func receiver(shape int, value *box) reflect.Value {
	switch shape {
	case 0:
		return reflect.Value{}
	case 1:
		var nilValue any
		return reflect.ValueOf(&nilValue).Elem()
	case 2:
		var nilValue public
		return reflect.ValueOf(&nilValue).Elem()
	case 3:
		return reflect.ValueOf(struct{}{})
	case 4:
		return reflect.ValueOf(*value)
	case 5:
		return reflect.ValueOf(value)
	case 6:
		var named public = *value
		return reflect.ValueOf(&named).Elem()
	case 7:
		var named public = value
		return reflect.ValueOf(&named).Elem()
	default:
		panic("unknown receiver shape")
	}
}

func observe(shape, state, argument, budget int) (out string, err error) {
	stored := box(state)
	v := receiver(shape, &stored)
	phase := "eager"
	defer func() {
		if caught := recover(); caught != nil {
			out = phase + "!" + fmt.Sprint(caught)
		}
	}()
	iterate := v.Methods()
	phase = "iterate"
	var events []string
	var names []string
	if shape >= 4 {
		names = []string{"Alpha", "Zulu"}
	}
	if shape == 5 {
		names = []string{"Alpha", "Middle", "Zulu"}
	}
	iterate(func(method reflect.Method, bound reflect.Value) bool {
		index := len(events)
		if index >= len(names) || method.Name != names[index] {
			err = fmt.Errorf("unexpected method %s at index %d", method.Name, index)
			return false
		}
		direct := v.Type().Method(index)
		if method.Index != index || method.Type != direct.Type || method.PkgPath != direct.PkgPath ||
			method.Func.IsValid() != (v.Kind() != reflect.Interface) ||
			bound.Type() != reflect.TypeFor[func(int) int]() || bound.CanAddr() || bound.CanSet() {
			err = fmt.Errorf("method %s returned incorrect metadata or receiver binding", method.Name)
			return false
		}
		result := bound.Call([]reflect.Value{reflect.ValueOf(argument)})
		events = append(events, fmt.Sprintf("%s:%d", method.Name, result[0].Int()))
		return len(events) <= budget
	})
	if err != nil {
		return "", err
	}
	if len(events) != min(len(names), budget+1) {
		return "", fmt.Errorf("visited %d methods, expected %d", len(events), min(len(names), budget+1))
	}
	if shape == 1 {
		stored = 0
	}
	return fmt.Sprintf("|%d|%s", stored, strings.Join(events, ",")), nil
}

func run() error {
	var input strings.Builder
	var rows []string
	for shape := range 8 {
		for _, state := range []int{-3, 0, 7} {
			for _, argument := range []int{-2, 0, 5} {
				for budget := range 5 {
					got, err := observe(shape, state, argument, budget)
					if err != nil {
						return fmt.Errorf("shape=%d state=%d argument=%d budget=%d: %w", shape, state, argument, budget, err)
					}
					fmt.Fprintf(&input, "%d %d %d %d\n", shape, state, argument, budget)
					rows = append(rows, got)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-value-methods-iter", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.Value.Methods profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
