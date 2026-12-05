package main

import (
	"fmt"
	"iter"
	"log"
	"reflect"
	"slices"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type Leaf struct {
	Promoted int
}

type fieldFixture struct {
	Title string `json:"title"`
	*Leaf
	hidden bool
}

func walk(sequence iter.Seq[reflect.StructField], budget int) ([]string, error) {
	wantTypes := []reflect.Type{reflect.TypeFor[string](), reflect.TypeFor[*Leaf](), reflect.TypeFor[bool]()}
	wantNames := []string{"Title", "Leaf", "hidden"}
	var names []string
	var problem error
	sequence(func(field reflect.StructField) bool {
		index := len(names)
		names = append(names, field.Name)
		if index >= len(wantNames) || field.Name != wantNames[index] || field.Type != wantTypes[index] ||
			!slices.Equal(field.Index, []int{index}) || field.Anonymous != (index == 1) ||
			field.IsExported() != (index != 2) ||
			(index == 0 && field.Tag.Get("json") != "title") {
			problem = fmt.Errorf("unexpected field at callback %d: %+v", index, field)
			return false
		}
		return len(names) <= budget
	})
	return names, problem
}

func constructionPanic(t reflect.Type) (caught any) {
	defer func() { caught = recover() }()
	_ = t.Fields()
	return nil
}

func run() error {
	sequence := reflect.TypeFor[fieldFixture]().Fields()
	for _, trace := range []struct {
		budget int
		want   []string
	}{
		{0, []string{"Title"}},
		{9, []string{"Title", "Leaf", "hidden"}},
		{1, []string{"Title", "Leaf"}},
	} {
		got, err := walk(sequence, trace.budget)
		if err != nil {
			return err
		}
		if !slices.Equal(got, trace.want) {
			return fmt.Errorf("budget %d: Go yielded %v, want %v", trace.budget, got, trace.want)
		}
	}
	reflect.TypeFor[struct{}]().Fields()(func(field reflect.StructField) bool {
		log.Fatalf("empty Go iterator yielded %+v", field)
		return false
	})
	const panicMessage = "reflect: Fields of non-struct type int"
	if got := constructionPanic(reflect.TypeFor[int]()); got != panicMessage {
		return fmt.Errorf("iterator construction panic = %v, want %q", got, panicMessage)
	}
	const input = "1 0 9 31 7 11\n1 9 1 31 7 11\n1 0 9\n0 105 110 116\n"
	want := []string{"|31|31,7,11", "|31,7,11|31,7", "||", "!" + panicMessage}
	for i, got := range check.LeanRows("godiff-reflect-type-fields", len(want), strings.NewReader(input)) {
		if got != want[i] {
			return fmt.Errorf("control %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent Fields restart, stop, empty, and eager panic controls.")
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
