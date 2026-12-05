package main

import (
	"fmt"
	"log"
	"reflect"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type Embed struct{ Promoted int }
type sample struct {
	First int `db:"first"`
	Embed
	hidden int
	Last   int
}

func receiver(shape, n int, addressable bool) (reflect.Value, *sample) {
	holder := &sample{n, Embed{n + 1}, n + 2, n + 4}
	switch shape {
	case 0:
		return reflect.Value{}, nil
	case 1:
		return reflect.ValueOf(n), nil
	case 2:
		return reflect.ValueOf(holder), nil
	case 3:
		if addressable {
			return reflect.ValueOf(&struct{}{}).Elem(), nil
		}
		return reflect.ValueOf(struct{}{}), nil
	case 4:
		value := struct{ X, Y int }{n, n + 1}
		if addressable {
			return reflect.ValueOf(&value).Elem(), nil
		}
		return reflect.ValueOf(value), nil
	case 5:
		if addressable {
			return reflect.ValueOf(holder).Elem(), holder
		}
		return reflect.ValueOf(*holder), nil
	default:
		panic("unknown fixture")
	}
}

func eagerError(v reflect.Value) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			out = "!" + fmt.Sprint(caught)
		}
	}()
	_ = v.Fields()
	return "returned"
}

func payload(v reflect.Value) int64 {
	if v.Kind() == reflect.Struct {
		return v.Field(0).Int()
	}
	return v.Int()
}

func observe(shape, n, budget int, addressable, mutate bool) (string, error) {
	v, holder := receiver(shape, n, addressable)
	if shape < 3 {
		return eagerError(v), nil
	}
	iterator := v.Fields()
	var fields []string
	var checkErr error
	index := 0
	iterator(func(meta reflect.StructField, field reflect.Value) bool {
		if index >= v.NumField() || !reflect.DeepEqual(meta, v.Type().Field(index)) {
			checkErr = fmt.Errorf("yielded incorrect direct field metadata at %d", index)
			return false
		}
		direct := v.Field(index)
		if field.Type() != direct.Type() || payload(field) != payload(direct) ||
			field.CanInterface() != direct.CanInterface() || field.CanAddr() != direct.CanAddr() ||
			field.CanSet() != direct.CanSet() {
			checkErr = fmt.Errorf("yielded incorrect field value at %d", index)
			return false
		}
		fields = append(fields, fmt.Sprintf("%s:%s:%t:%s:%t:%t:%t:%d",
			meta.Name, meta.Tag, meta.Anonymous, field.Kind(), meta.IsExported(), field.CanAddr(), field.CanSet(), payload(field)))
		if index == 0 && holder != nil {
			old := holder.First
			field.SetInt(int64(old + 100))
			if holder.First != old+100 {
				checkErr = fmt.Errorf("yielded field does not alias addressable receiver")
				return false
			}
			holder.First = old
			if mutate {
				holder.Last += 10
			}
		}
		index++
		return index <= budget
	})
	if checkErr != nil {
		return "", checkErr
	}
	if index != min(v.NumField(), budget+1) {
		return "", fmt.Errorf("yield count %d ignored callback budget %d", index, budget)
	}
	return "|" + strings.Join(fields, ";"), nil
}

func run() error {
	var input strings.Builder
	var rows []string
	for shape := range 6 {
		for _, addressable := range []bool{false, true} {
			for _, mutate := range []bool{false, true} {
				for budget := range 7 {
					for _, n := range []int{-1, 0, 1} {
						observed, err := observe(shape, n, budget, addressable, mutate)
						if err != nil {
							return fmt.Errorf("shape=%d addressable=%t mutate=%t budget=%d n=%d: %w", shape, addressable, mutate, budget, n, err)
						}
						addr, mut := 0, 0
						if addressable {
							addr = 1
						}
						if mutate {
							mut = 1
						}
						fmt.Fprintf(&input, "%d %d %d %d %d\n", shape, addr, mut, budget, n)
						rows = append(rows, observed)
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-value-fields-iter", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.Value.Fields iterator profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
