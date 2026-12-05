package main

import (
	"fmt"
	"iter"
	"log"
	"reflect"
	"slices"
)

type receiver struct{ total int }

func (r *receiver) Add(n int) int  { r.total += n; return r.total }
func (r *receiver) Read(n int) int { return r.total + n }

func panicValue(run func()) (value any) {
	defer func() { value = recover() }()
	run()
	return
}

func main() {
	var empty any
	var withMethod interface{ Read(int) int }
	cases := []struct {
		value              reflect.Value
		eager, duringVisit string
	}{
		{reflect.ValueOf(&empty).Elem(), "", ""},
		{reflect.ValueOf(&withMethod).Elem(), "", "reflect: Method on nil interface value"},
		{reflect.Value{}, "reflect: call of reflect.Value.Type on zero Value", ""},
	}
	for i, c := range cases {
		var sequence iter.Seq2[reflect.Method, reflect.Value]
		if got := panicValue(func() { sequence = c.value.Methods() }); panicText(got) != c.eager {
			log.Fatalf("case %d: unexpected construction panic %v", i, got)
		}
		if c.eager != "" {
			continue
		}
		visits := 0
		if got := panicValue(func() {
			sequence(func(reflect.Method, reflect.Value) bool { visits++; return true })
		}); visits != 0 || panicText(got) != c.duringVisit {
			log.Fatalf("case %d: traversal panic %v after %d visits", i, got, visits)
		}
	}

	item := receiver{total: 10}
	sequence := reflect.ValueOf(&item).Methods()
	var names []string
	var results []int64
	for meta, bound := range sequence {
		names = append(names, meta.Name)
		results = append(results, bound.Call([]reflect.Value{reflect.ValueOf(2)})[0].Int())
	}
	if !slices.Equal(names, []string{"Add", "Read"}) ||
		!slices.Equal(results, []int64{12, 14}) || item.total != 12 {
		log.Fatalf("receiver ordering or mutation failed: %v %v %d", names, results, item.total)
	}
	visits := 0
	sequence(func(reflect.Method, reflect.Value) bool { visits++; return false })
	if visits != 1 {
		log.Fatalf("stopping callback observed %d methods, want 1", visits)
	}
	fmt.Println("Methods controls passed for eager and lazy panic, empty iteration, bound calls, and early stop.")
}

func panicText(value any) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}
